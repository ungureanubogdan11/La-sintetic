package router_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/config"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/router"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/teststorage"
)

type profileJSON struct {
	ID          uint64     `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	IsPublic    bool       `json:"is_public"`
	AvatarURL   *string    `json:"avatar_url"`
	CreatedAt   *time.Time `json:"created_at"`
	Deactivated bool       `json:"deactivated"`
}

const (
	mePath     = "/api/users/me"
	avatarPath = "/api/users/me/avatar"
)

func profilePath(id uint64) string { return fmt.Sprintf("/api/users/%d", id) }

func callProfile(t *testing.T, api http.Handler, method, path, body, token string) profileJSON {
	t.Helper()
	raw := send(t, api, method, path, body, token, 200)
	var res struct{ Data profileJSON }
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatalf("%v; body: %s", err, raw)
	}
	return res.Data
}

func testPNG(t *testing.T, c color.Color) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 60, 40))
	for i := range 60 * 40 {
		img.Set(i%60, i/60, c)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestUpdateProfile(t *testing.T) {
	api, _ := newAPI(t)
	id, ana := signUp(t, api, "Ana")
	signUp(t, api, "Mihai")

	got := callProfile(t, api, "PATCH", mePath, `{"name":"  Ana   Maria ","is_public":false,"role":"admin"}`, ana)
	if got.ID != id || got.Name != "Ana Maria" || got.IsPublic || got.Role != "member" || got.Email != "ana@example.com" {
		t.Errorf("unexpected profile: %+v", got)
	}
	if got := callProfile(t, api, "PATCH", mePath, `{}`, ana); got.Name != "Ana Maria" || got.IsPublic {
		t.Errorf("empty update changed the profile: %+v", got)
	}

	for body, field := range map[string]string{
		`{"name":" "}`: "name",
		fmt.Sprintf(`{"name":%q}`, strings.Repeat("a", 101)): "name",
		`{"email":"nope"}`:                                                   "email",
		`{"email":"new@example.com"}`:                                        "current_password",
		`{"email":"new@example.com","current_password":"wrong"}`:             "current_password",
		`{"name":"Changed","email":"new@example.com","current_password":""}`: "current_password",
	} {
		if res := call(t, api, "PATCH", mePath, body, ana, 400); res.Error.Details[field] == "" {
			t.Errorf("%s: details = %v, want %q", body, res.Error.Details, field)
		}
	}
	call(t, api, "PATCH", mePath, `{"email":"MIHAI@example.com","current_password":"parola123"}`, ana, 409)
	if me := callProfile(t, api, "GET", "/api/auth/me", "", ana); me.Name != "Ana Maria" || me.Email != "ana@example.com" {
		t.Errorf("a refused update changed the profile: %+v", me)
	}

	callProfile(t, api, "PATCH", mePath, `{"name":"Ana","email":"ANA@example.com"}`, ana)
	got = callProfile(t, api, "PATCH", mePath, `{"email":"New@Example.com","current_password":"parola123"}`, ana)
	if got.Email != "new@example.com" {
		t.Errorf("email = %q", got.Email)
	}
	call(t, api, "POST", "/api/auth/login", `{"email":"new@example.com","password":"parola123"}`, "", 200)
	send(t, api, "PATCH", mePath, `{"name":"X"}`, "", 401)
}

func TestChangePassword(t *testing.T) {
	api, _ := newAPI(t)
	_, first := signUp(t, api, "Ana")
	_, mihai := signUp(t, api, "Mihai")
	const path = "/api/auth/password"
	login := func(password string, status int) response {
		return call(t, api, "POST", "/api/auth/login", fmt.Sprintf(`{"email":"ana@example.com","password":%q}`, password), "", status)
	}
	second := login("parola123", 200).Data.Token

	for body, field := range map[string]string{
		`{"current_password":"wrong","new_password":"parola-noua"}`:                                "current_password",
		`{"new_password":"parola-noua"}`:                                                           "current_password",
		`{"current_password":"parola123","new_password":"scurta"}`:                                 "new_password",
		fmt.Sprintf(`{"current_password":"parola123","new_password":%q}`, strings.Repeat("ă", 40)): "new_password",
	} {
		if res := call(t, api, "POST", path, body, first, 400); res.Error.Details[field] == "" {
			t.Errorf("%s: details = %v, want %q", body, res.Error.Details, field)
		}
	}
	const change = `{"current_password":"parola123","new_password":"parola-noua"}`
	send(t, api, "POST", path, change, "", 401)
	send(t, api, "GET", "/api/auth/me", "", second, 200)

	res := call(t, api, "POST", path, change, first, 200)
	send(t, api, "GET", "/api/auth/me", "", first, 401)
	send(t, api, "GET", "/api/auth/me", "", second, 401)
	send(t, api, "GET", "/api/auth/me", "", res.Data.Token, 200)
	send(t, api, "GET", "/api/auth/me", "", mihai, 200)
	login("parola123", 401)
	login("parola-noua", 200)
}

func TestProfileVisibility(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	organizerID, organizer := signUp(t, api, "Organizer")
	ionID, ion := signUp(t, api, "Ion")
	_, mate := signUp(t, api, "Mate")
	_, waiting := signUp(t, api, "Waiting")
	_, stranger := signUp(t, api, "Stranger")
	_, admin := signUpAdmin(t, api, db, "Admin")

	m := f.match(organizerID, "Arena", "Iasi", time.Now().Add(time.Hour), 100)
	join(t, api, m.ID, "field", ion)
	join(t, api, m.ID, "goalkeeper", mate)
	f.signUps(m, 7, models.PositionField, models.RegistrationConfirmed)
	join(t, api, m.ID, "field", waiting)

	viewers := []struct{ name, token string }{
		{"guest", ""}, {"stranger", stranger}, {"organizer", organizer}, {"waiting", waiting},
		{"mate", mate}, {"admin", admin}, {"self", ion},
	}
	check := func(when string, allowed ...string) {
		t.Helper()
		for _, v := range viewers {
			visible := strings.Contains(","+strings.Join(allowed, ",")+",", ","+v.name+",")
			want := 200
			if !visible && v.token == "" {
				want = 401
			} else if !visible {
				want = 403
			}
			raw := send(t, api, "GET", profilePath(ionID), "", v.token, want)
			if strings.Contains(raw, "Ion") != visible || strings.Contains(raw, "@") {
				t.Errorf("%s, %s: profile = %s", when, v.name, raw)
			}

			raw = send(t, api, "GET", signUpsPath(m.ID), "", v.token, 200)
			var res struct{ Data []registrationJSON }
			if err := json.Unmarshal([]byte(raw), &res); err != nil {
				t.Fatal(err)
			}
			var signedUp int64
			db.Model(&models.Registration{}).Where("match_id = ? AND status <> 'withdrawn'", m.ID).Count(&signedUp)
			if len(res.Data) != int(signedUp) {
				t.Errorf("%s, %s: %d participants, want %d", when, v.name, len(res.Data), signedUp)
			}
			hidden := strings.Count(raw, `"user":null`)
			if strings.Contains(raw, `"Ion"`) != visible || strings.Contains(raw, fmt.Sprintf(`"user":{"id":%d,`, ionID)) != visible || hidden == 1 == visible {
				t.Errorf("%s, %s: participants = %s", when, v.name, raw)
			}
		}
	}

	check("public", "guest", "stranger", "organizer", "waiting", "mate", "admin", "self")
	callProfile(t, api, "PATCH", mePath, `{"is_public":false}`, ion)
	check("private", "mate", "admin", "self")

	db.Model(m).Update("starts_at", time.Now().Add(-48*time.Hour))
	db.Model(m).Update("ends_at", time.Now().Add(-47*time.Hour))
	check("past match", "mate", "admin", "self")

	db.Model(m).Updates(map[string]any{"status": models.MatchCancelled, "cancelled_at": time.Now()})
	check("cancelled match", "admin", "self")

	full := f.match(organizerID, "Full", "Iasi", time.Now().Add(time.Hour), 100)
	f.signUps(full, 8, models.PositionField, models.RegistrationConfirmed)
	join(t, api, full.ID, "goalkeeper", mate)
	if r := join(t, api, full.ID, "field", ion); r.Status != "waitlisted" {
		t.Fatalf("sign-up = %s, want waitlisted", r)
	}
	check("on the waitlist", "admin", "self")

	other := f.match(organizerID, "Other", "Iasi", time.Now().Add(time.Hour), 100)
	join(t, api, other.ID, "field", ion)
	check("not in the other match", "admin", "self")
	join(t, api, other.ID, "field", stranger)
	check("other match", "stranger", "admin", "self")
	withdraw(t, api, other.ID, stranger)
	check("after a withdrawal", "admin", "self")

	send(t, api, "GET", profilePath(ionID+1000), "", ion, 404)
	send(t, api, "GET", "/api/users/abc", "", ion, 404)
}

func TestPrivateOrganizer(t *testing.T) {
	api, _ := newAPI(t)
	_, ion := signUp(t, api, "Ion")
	_, mate := signUp(t, api, "Mate")
	_, stranger := signUp(t, api, "Stranger")
	start := time.Now().Add(time.Hour)
	callProfile(t, api, "PATCH", mePath, `{"is_public":false}`, ion)
	m := callMatch(t, api, "POST", "/api/matches", matchBody(start, start.Add(time.Hour), "10000"), ion, 201)
	if m.Organizer.Name != "Ion" {
		t.Errorf("own match: organizer = %+v", m.Organizer)
	}
	join(t, api, m.ID, "field", ion)
	join(t, api, m.ID, "field", mate)

	for token, visible := range map[string]bool{"": false, stranger: false, mate: true, ion: true} {
		for _, path := range []string{"/api/matches", matchPath(m.ID)} {
			raw := send(t, api, "GET", path, "", token, 200)
			if strings.Contains(raw, "Ion") != visible || strings.Contains(raw, `"organizer":null`) == visible {
				t.Errorf("%s, visible %v: %s", path, visible, raw)
			}
		}
	}
	if p := listMatches(t, api, "/api/users/me/registrations", mate); p.Data[0].Organizer.Name != "Ion" {
		t.Errorf("my sign-ups: organizer = %+v", p.Data[0].Organizer)
	}
}

func TestAvatar(t *testing.T) {
	files := teststorage.New(t)
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	id, ana := signUp(t, api, "Ana")
	_, stranger := signUp(t, api, "Stranger")

	first := callProfile(t, api, "PUT", avatarPath, testPNG(t, color.RGBA{R: 255, A: 255}), ana)
	if first.AvatarURL == nil {
		t.Fatal("no avatar_url after the upload")
	}
	req := httptest.NewRequest("GET", *first.AvatarURL, nil)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("picture: status %d, headers %v", rec.Code, rec.Header())
	}
	img, err := jpeg.Decode(rec.Body)
	if err != nil || img.Bounds().Dx() != 512 || img.Bounds().Dy() != 512 {
		t.Fatalf("picture: %v", err)
	}

	for name, body := range map[string]string{
		"empty": "", "text": "hello", "truncated": testPNG(t, color.White)[:60], "over 5 MB": strings.Repeat("x", 5<<20+1),
	} {
		if res := call(t, api, "PUT", avatarPath, body, ana, 400); strings.Contains(res.raw, "5 MB") != (name == "over 5 MB") {
			t.Errorf("%s: %s", name, res.raw)
		}
	}
	send(t, api, "PUT", avatarPath, testPNG(t, color.White), "", 401)
	send(t, api, "DELETE", avatarPath, "", "", 401)
	if got := files(); len(got) != 1 || !strings.HasSuffix(*first.AvatarURL, "/"+got[0]) {
		t.Errorf("files = %v, want only %s", got, *first.AvatarURL)
	}

	second := callProfile(t, api, "PUT", avatarPath, testPNG(t, color.RGBA{B: 255, A: 255}), ana)
	if *second.AvatarURL == *first.AvatarURL {
		t.Error("the new picture has the old name")
	}
	send(t, api, "GET", *first.AvatarURL, "", "", 404)
	send(t, api, "GET", *second.AvatarURL, "", "", 200)

	m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 100)
	join(t, api, m.ID, "field", ana)
	shown := func(token string) bool {
		return strings.Contains(send(t, api, "GET", signUpsPath(m.ID), "", token, 200), *second.AvatarURL)
	}
	if got := callProfile(t, api, "GET", profilePath(id), "", ""); got.AvatarURL == nil || *got.AvatarURL != *second.AvatarURL || !shown("") {
		t.Errorf("public picture is missing: %+v", got)
	}
	callProfile(t, api, "PATCH", mePath, `{"is_public":false}`, ana)
	if shown("") || shown(stranger) || !shown(ana) {
		t.Error("private picture is shown to the wrong people")
	}

	if got := callProfile(t, api, "DELETE", avatarPath, "", ana); got.AvatarURL != nil {
		t.Errorf("avatar_url = %q after removal", *got.AvatarURL)
	}
	callProfile(t, api, "DELETE", avatarPath, "", ana)
	if got := files(); len(got) != 0 {
		t.Errorf("files left: %v", got)
	}
	for _, name := range []string{"x.jpg", "..%2F..%2Fsecret", strings.Repeat("A", 26) + ".jpg", strings.Repeat("A", 26) + ".png"} {
		send(t, api, "GET", "/api/avatars/"+name, "", "", 404)
	}
}

func TestDeactivatedProfile(t *testing.T) {
	teststorage.New(t)
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	id, ana := signUp(t, api, "Ana")
	_, admin := signUpAdmin(t, api, db, "Admin")
	m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 100)
	join(t, api, m.ID, "field", ana)
	callProfile(t, api, "PUT", avatarPath, testPNG(t, color.White), ana)
	db.Model(m).Updates(map[string]any{"starts_at": time.Now().Add(-2 * time.Hour), "ends_at": time.Now().Add(-time.Hour)})
	callUser(t, api, "POST", userPath(id)+"/deactivate", "", admin)

	got := callProfile(t, api, "GET", profilePath(id), "", "")
	if got.Name != "Ana" || !got.Deactivated || got.AvatarURL != nil || got.CreatedAt != nil {
		t.Errorf("deactivated profile = %+v", got)
	}
	if raw := send(t, api, "GET", signUpsPath(m.ID), "", "", 200); !strings.Contains(raw, "Ana") || strings.Contains(raw, "/api/avatars/") {
		t.Errorf("participants = %s", raw)
	}
}

func TestStorageDown(t *testing.T) {
	_, db := newAPI(t)
	s3 := teststorage.Config()
	s3.Endpoint = "http://127.0.0.1:1"
	api, err := router.New(config.Config{JWTSecret: testSecret, JWTTTL: time.Hour, S3: s3}, db)
	if err != nil {
		t.Fatal(err)
	}
	id, ana := signUp(t, api, "Ana")

	res := call(t, api, "PUT", avatarPath, testPNG(t, color.White), ana, 503)
	if res.Error.Code != "unavailable" || strings.Contains(res.raw, "127.0.0.1") {
		t.Errorf("upload: %s", res.raw)
	}
	send(t, api, "GET", "/api/avatars/"+strings.Repeat("A", 26)+".jpg", "", "", 503)

	name := strings.Repeat("A", 26) + ".jpg"
	db.Model(&models.User{}).Where("id = ?", id).Update("avatar_url", name)
	if got := callProfile(t, api, "GET", profilePath(id), "", ""); got.AvatarURL == nil {
		t.Errorf("profile = %+v", got)
	}
	if got := callProfile(t, api, "DELETE", avatarPath, "", ana); got.AvatarURL != nil {
		t.Errorf("picture not removed: %+v", got)
	}
}

func TestProfileChangesAtTheSameMoment(t *testing.T) {
	files := teststorage.New(t)
	api, db := newAPI(t)
	_, admin := signUpAdmin(t, api, db, "Admin")

	for i := range 5 {
		name := fmt.Sprintf("Player%d", i)
		id, token := signUp(t, api, name)
		email := fmt.Sprintf("changed%d@example.com", i)
		parallel(
			func() { request(api, "PATCH", mePath, `{"name":"Renamed","is_public":false}`, token) },
			func() { request(api, "PATCH", userPath(id), fmt.Sprintf(`{"email":%q,"role":"admin"}`, email), admin) },
			func() { request(api, "PUT", avatarPath, testPNG(t, color.White), token) },
			func() { request(api, "PUT", avatarPath, testPNG(t, color.Black), token) },
		)
		got := callProfile(t, api, "GET", "/api/auth/me", "", token)
		if got.Name != "Renamed" || got.IsPublic || got.Email != email || got.Role != "admin" || got.AvatarURL == nil {
			t.Fatalf("a change was lost: %+v", got)
		}
		if n := len(files()); n != i+1 {
			t.Fatalf("%d files for %d players", n, i+1)
		}

		codes := make([]int, 2)
		change := func(i int) func() {
			return func() {
				body := fmt.Sprintf(`{"current_password":"parola123","new_password":"parola-noua-%d"}`, i)
				codes[i] = request(api, "POST", "/api/auth/password", body, token)
			}
		}
		parallel(change(0), change(1))
		if codes[0] == 200 == (codes[1] == 200) {
			t.Fatalf("password changes: %v, want exactly one 200", codes)
		}
	}
}
