package router_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

type userJSON struct {
	account
	DeactivatedAt *time.Time `json:"deactivated_at"`
}

func userPath(id uint64) string { return fmt.Sprintf("/api/admin/users/%d", id) }

func callUser(t *testing.T, api http.Handler, method, path, body, token string) userJSON {
	t.Helper()
	raw := send(t, api, method, path, body, token, 200)
	var res struct{ Data userJSON }
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatalf("%v; body: %s", err, raw)
	}
	return res.Data
}

func signUpAdmin(t *testing.T, api http.Handler, db *gorm.DB, name string) (uint64, string) {
	t.Helper()
	id, token := signUp(t, api, name)
	makeAdmin(t, db, id)
	return id, token
}

func makeAdmin(t *testing.T, db *gorm.DB, ids ...uint64) {
	t.Helper()
	err := db.Model(&models.User{}).Where("id IN ?", ids).
		Updates(map[string]any{"role": models.RoleAdmin, "deactivated_at": nil, "token_version": 1}).Error
	if err != nil {
		t.Fatal(err)
	}
}

func activeAdmins(t *testing.T, db *gorm.DB) int64 {
	t.Helper()
	var n int64
	err := db.Model(&models.User{}).Where("role = 'admin' AND deactivated_at IS NULL").Count(&n).Error
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func parallel(actions ...func()) {
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, action := range actions {
		wg.Go(func() {
			<-start
			action()
		})
	}
	close(start)
	wg.Wait()
}

func request(api http.Handler, method, path, body, token string) int {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	return rec.Code
}

func TestAdminRoutesNeedAdmin(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	danID, dan := signUp(t, api, "Dan")
	_, admin := signUpAdmin(t, api, db, "Admin")
	m := f.match(danID, "Arena", "Iasi", time.Now().Add(time.Hour), 100)
	f.signUps(m, 1, models.PositionField, models.RegistrationConfirmed)
	target := f.user()

	for _, r := range []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/api/admin/users", "", 200},
		{"PATCH", userPath(target), `{"name":"New"}`, 200},
		{"POST", userPath(target) + "/deactivate", "", 200},
		{"POST", userPath(target) + "/reactivate", "", 200},
		{"GET", "/api/admin/matches", "", 200},
		{"DELETE", fmt.Sprintf("%s/%d", signUpsPath(m.ID), target-1), "", 204},
	} {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			send(t, api, r.method, r.path, r.body, "", 401)
			send(t, api, r.method, r.path, r.body, dan, 403)
			send(t, api, r.method, r.path, r.body, admin, r.want)
		})
	}

	for _, id := range []string{"999999", "0", "x"} {
		send(t, api, "PATCH", "/api/admin/users/"+id, `{"name":"New"}`, admin, 404)
		send(t, api, "POST", "/api/admin/users/"+id+"/deactivate", "", admin, 404)
		send(t, api, "POST", "/api/admin/users/"+id+"/reactivate", "", admin, 404)
		send(t, api, "DELETE", signUpsPath(m.ID)+"/"+id, "", admin, 404)
	}
}

func TestAdminListUsers(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	_, admin := signUpAdmin(t, api, db, "Zoe")
	deactivated := time.Now()
	for i, u := range []models.User{
		{Name: "Ștefan 100%", Email: "one@example.com"},
		{Name: "Sorin_B", Email: "two@example.com", DeactivatedAt: &deactivated},
		{Name: "Tudor", Email: "stefania@example.com"},
	} {
		u.PasswordHash, u.Role, u.TokenVersion = "x", models.RoleMember, 1
		u.CreatedAt = time.Now().Add(time.Duration(i-10) * time.Hour)
		f.insert(&u)
	}

	const all = "Sorin_B,Ștefan 100%,Tudor,Zoe"
	list := func(t *testing.T, query string) (string, int) {
		t.Helper()
		raw := send(t, api, "GET", "/api/admin/users?"+query, "", admin, 200)
		var res struct {
			Data []userJSON
			Meta struct{ Total int }
		}
		if err := json.Unmarshal([]byte(raw), &res); err != nil {
			t.Fatal(err)
		}
		names := make([]string, len(res.Data))
		for i, u := range res.Data {
			names[i] = u.Name
		}
		if strings.Contains(raw, "password") {
			t.Errorf("password data is exposed: %s", raw)
		}
		return strings.Join(names, ","), res.Meta.Total
	}

	for _, tt := range []struct {
		query     url.Values
		want      string
		wantTotal int
	}{
		{url.Values{}, all, 4},
		{url.Values{"order": {"desc"}}, "Zoe,Tudor,Ștefan 100%,Sorin_B", 4},
		{url.Values{"sort": {"created_at"}}, "Ștefan 100%,Sorin_B,Tudor,Zoe", 4},
		{url.Values{"sort": {"created_at"}, "order": {"desc"}}, "Zoe,Tudor,Sorin_B,Ștefan 100%", 4},
		{url.Values{"q": {"ștefan"}}, "Ștefan 100%", 1},
		{url.Values{"q": {"STEFANIA@"}}, "Tudor", 1},
		{url.Values{"q": {"%"}}, "Ștefan 100%", 1},
		{url.Values{"q": {"_"}}, "Sorin_B", 1},
		{url.Values{"q": {`' OR 1=1 --`}}, "", 0},
		{url.Values{"role": {"admin"}}, "Zoe", 1},
		{url.Values{"role": {"member"}, "active": {"true"}}, "Ștefan 100%,Tudor", 2},
		{url.Values{"active": {"false"}}, "Sorin_B", 1},
		{url.Values{"page": {"2"}, "page_size": {"3"}}, "Zoe", 4},
	} {
		t.Run(tt.query.Encode(), func(t *testing.T) {
			if got, total := list(t, tt.query.Encode()); got != tt.want || total != tt.wantTotal {
				t.Errorf("got %q (total %d), want %q (total %d)", got, total, tt.want, tt.wantTotal)
			}
		})
	}
	for _, query := range []string{"role=owner", "active=maybe", "sort=email", "order=up", "page=0", "q=%00"} {
		send(t, api, "GET", "/api/admin/users?"+query, "", admin, 400)
	}
}

func TestAdminUpdateUser(t *testing.T) {
	api, db := newAPI(t)
	adminID, admin := signUpAdmin(t, api, db, "Admin")
	danID, dan := signUp(t, api, "Dan")
	signUp(t, api, "Ana")

	got := callUser(t, api, "PATCH", userPath(danID), `{"name":"  Dan   Pop ","email":"Dan.Pop@Example.com"}`, admin)
	if got.Name != "Dan Pop" || got.Email != "dan.pop@example.com" || got.Role != "member" {
		t.Errorf("updated user = %+v", got)
	}
	send(t, api, "POST", "/api/auth/login", `{"email":"dan.pop@example.com","password":"parola123"}`, "", 200)

	send(t, api, "GET", "/api/admin/users", "", dan, 403)
	callUser(t, api, "PATCH", userPath(danID), `{"role":"admin"}`, admin)
	send(t, api, "GET", "/api/admin/users", "", dan, 200)
	callUser(t, api, "PATCH", userPath(danID), `{"role":"member"}`, admin)
	send(t, api, "GET", "/api/admin/users", "", dan, 403)

	for _, body := range []string{
		``, `{"name":""}`, `{"name":"  "}`, `{"name":"` + strings.Repeat("a", 101) + `"}`, `{"name":"a\u0000"}`,
		`{"email":""}`, `{"email":"nope"}`, `{"role":""}`, `{"role":"owner"}`, `{"role":1}`,
	} {
		send(t, api, "PATCH", userPath(danID), body, admin, 400)
	}
	send(t, api, "PATCH", userPath(danID), `{"email":"ANA@example.com"}`, admin, 409)

	signUpAdmin(t, api, db, "Another")
	send(t, api, "PATCH", userPath(adminID), `{"role":"member"}`, admin, 409)
	if got := callUser(t, api, "PATCH", userPath(adminID), `{"name":"Boss","role":"admin"}`, admin); got.Name != "Boss" {
		t.Errorf("own account = %+v", got)
	}
}

func TestDeactivateUser(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	adminID, admin := signUpAdmin(t, api, db, "Admin")
	danID, dan := signUp(t, api, "Dan")
	_, ana := signUp(t, api, "Ana")
	const login = `{"email":"dan@example.com","password":"parola123"}`

	owner := f.user()
	in := func(d time.Duration) time.Time { return time.Now().Add(d) }
	full := f.match(owner, "Full", "Iasi", in(time.Hour), 100)
	join(t, api, full.ID, "field", dan)
	f.signUps(full, 7, models.PositionField, models.RegistrationConfirmed)
	join(t, api, full.ID, "field", ana)
	waiting := f.match(owner, "Waiting", "Iasi", in(2*time.Hour), 100)
	f.signUps(waiting, 2, models.PositionGoalkeeper, models.RegistrationConfirmed)
	join(t, api, waiting.ID, "goalkeeper", dan)

	past := f.match(danID, "Past", "Iasi", in(-3*time.Hour), 100)
	f.insert(&models.Registration{
		MatchID: past.ID, UserID: danID, Position: models.PositionField, Status: models.RegistrationConfirmed,
	})

	organized := f.match(danID, "Organized", "Iasi", in(time.Hour), 100)
	send(t, api, "POST", userPath(danID)+"/deactivate", "", admin, 409)
	expectSignUp(t, api, full.ID, dan, "field confirmed")
	send(t, api, "POST", matchPath(organized.ID)+"/cancel", "", admin, 200)

	if got := callUser(t, api, "POST", userPath(danID)+"/deactivate", "", admin); got.DeactivatedAt == nil {
		t.Errorf("deactivated user = %+v", got)
	}
	send(t, api, "POST", userPath(danID)+"/deactivate", "", admin, 409)

	send(t, api, "GET", "/api/auth/me", "", dan, 401)
	send(t, api, "POST", "/api/auth/login", login, "", 403)
	send(t, api, "POST", "/api/auth/login", `{"email":"dan@example.com","password":"wrong-password"}`, "", 401)
	send(t, api, "POST", "/api/auth/register", `{"name":"Dan","email":"dan@example.com","password":"parola123"}`, "", 409)

	expectSignUp(t, api, full.ID, ana, "field confirmed")
	if n := countSignUps(t, db, waiting.ID, models.RegistrationWaitlisted); n != 0 {
		t.Errorf("%d still waiting, want 0", n)
	}
	if n := countSignUps(t, db, past.ID, models.RegistrationConfirmed); n != 1 {
		t.Errorf("%d players in the past match, want 1", n)
	}
	if got := callMatch(t, api, "GET", matchPath(past.ID), "", "", 200); got.Organizer.Name != "Dan" {
		t.Errorf("organizer of the past match = %+v", got.Organizer)
	}

	if got := callUser(t, api, "POST", userPath(danID)+"/reactivate", "", admin); got.DeactivatedAt != nil {
		t.Errorf("reactivated user = %+v", got)
	}
	send(t, api, "POST", userPath(danID)+"/reactivate", "", admin, 409)
	send(t, api, "GET", "/api/auth/me", "", dan, 401)
	res := call(t, api, "POST", "/api/auth/login", login, "", 200)
	expectSignUp(t, api, full.ID, res.Data.Token, "none")

	signUpAdmin(t, api, db, "Another")
	send(t, api, "POST", userPath(adminID)+"/deactivate", "", admin, 409)
}

func TestAdminRemovePlayer(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	_, admin := signUpAdmin(t, api, db, "Admin")
	danID, dan := signUp(t, api, "Dan")
	_, ana := signUp(t, api, "Ana")
	ownerID, owner := signUp(t, api, "Owner")
	m := f.match(ownerID, "Arena", "Iasi", time.Now().Add(time.Hour), 100)
	f.signUps(m, 1, models.PositionGoalkeeper, models.RegistrationConfirmed)
	join(t, api, m.ID, "goalkeeper", dan)
	join(t, api, m.ID, "goalkeeper", ana)
	remove := fmt.Sprintf("%s/%d", signUpsPath(m.ID), danID)

	send(t, api, "DELETE", remove, "", owner, 403)
	send(t, api, "DELETE", remove, "", admin, 204)
	expectSignUp(t, api, m.ID, dan, "none")
	expectSignUp(t, api, m.ID, ana, "goalkeeper confirmed")
	send(t, api, "DELETE", remove, "", admin, 404)

	if got := join(t, api, m.ID, "goalkeeper", dan).String(); got != "goalkeeper waitlisted 1" {
		t.Errorf("joined again as %q", got)
	}
	send(t, api, "POST", matchPath(m.ID)+"/cancel", "", owner, 200)
	send(t, api, "DELETE", remove, "", admin, 409)
}

func TestAdminListMatches(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	_, admin := signUpAdmin(t, api, db, "Admin")
	owner := f.user()
	f.match(owner, "Past", "Iasi", time.Now().Add(-3*time.Hour), 100)
	f.match(owner, "Running", "Iasi", time.Now().Add(-10*time.Minute), 100)
	f.match(owner, "Future", "Cluj", time.Now().Add(time.Hour), 100)
	for venue, startsIn := range map[string]time.Duration{"Cancelled past": -5 * time.Hour, "Cancelled": 2 * time.Hour} {
		m := f.match(owner, venue, "Cluj", time.Now().Add(startsIn), 100)
		err := db.Model(m).Updates(map[string]any{"status": models.MatchCancelled, "cancelled_at": time.Now()}).Error
		if err != nil {
			t.Fatal(err)
		}
	}

	for query, want := range map[string]string{
		"":                         "Cancelled past,Past,Running,Future,Cancelled",
		"state=upcoming":           "Future",
		"state=in_progress":        "Running",
		"state=completed":          "Past",
		"state=cancelled":          "Cancelled past,Cancelled",
		"state=cancelled&q=past":   "Cancelled past",
		"city=cluj&order=desc":     "Cancelled,Future,Cancelled past",
		"page=2&page_size=2":       "Running,Future",
		"state=completed&city=abc": "",
	} {
		t.Run(query, func(t *testing.T) {
			if got := venues(listMatches(t, api, "/api/admin/matches?"+query, admin)); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
	send(t, api, "GET", "/api/admin/matches?state=deleted", "", admin, 400)
	send(t, api, "GET", "/api/admin/matches?date=x", "", admin, 400)
	if got := venues(listMatches(t, api, "/api/matches?state=cancelled", admin)); got != "Future" {
		t.Errorf("public list = %q, want only upcoming matches", got)
	}
}

func TestLastAdminStays(t *testing.T) {
	api, db := newAPI(t)
	firstID, first := signUpAdmin(t, api, db, "First")
	secondID, second := signUpAdmin(t, api, db, "Second")

	for _, action := range []struct{ name, method, suffix, body string }{
		{"demote", "PATCH", "", `{"role":"member"}`},
		{"deactivate", "POST", "/deactivate", ""},
	} {
		t.Run(action.name, func(t *testing.T) {
			for range 10 {
				makeAdmin(t, db, firstID, secondID)
				parallel(
					func() { request(api, action.method, userPath(secondID)+action.suffix, action.body, first) },
					func() { request(api, action.method, userPath(firstID)+action.suffix, action.body, second) },
				)
				if n := activeAdmins(t, db); n != 1 {
					t.Fatalf("%d active admins left, want 1", n)
				}
			}
		})
	}
}

func TestDeactivateDuringOtherRequests(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	_, admin := signUpAdmin(t, api, db, "Admin")
	owner := f.user()
	start := time.Now().Add(time.Hour)

	for round := range 10 {
		playerID, player := signUp(t, api, fmt.Sprintf("Leaver%d", round))
		_, rival := signUp(t, api, fmt.Sprintf("Rival%d", round))
		joining := f.match(owner, "Joining", "Iasi", start, 100)
		leaving := f.match(owner, "Leaving", "Iasi", start, 100)
		f.signUps(leaving, 7, models.PositionField, models.RegistrationConfirmed)
		join(t, api, leaving.ID, "field", player)

		var deactivated int
		parallel(
			func() { deactivated = request(api, "POST", userPath(playerID)+"/deactivate", "", admin) },
			func() { request(api, "POST", signUpsPath(joining.ID), `{"position":"field"}`, player) },
			func() { request(api, "POST", signUpsPath(leaving.ID), `{"position":"field"}`, rival) },
			func() { request(api, "POST", "/api/matches", matchBody(start, start.Add(time.Hour), "100"), player) },
		)

		var active, organized int64
		if err := db.Model(&models.Registration{}).Where("user_id = ? AND status <> 'withdrawn'", playerID).Count(&active).Error; err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&models.Match{}).Where("organizer_id = ?", playerID).Count(&organized).Error; err != nil {
			t.Fatal(err)
		}
		switch deactivated {
		case 200:
			if active != 0 || organized != 0 {
				t.Fatalf("deactivated user has %d sign-ups and %d matches", active, organized)
			}
			if n := countSignUps(t, db, leaving.ID, models.RegistrationConfirmed); n != 8 {
				t.Fatalf("%d confirmed, want 8 after the promotion", n)
			}
		case 409:
			if organized != 1 {
				t.Fatalf("deactivation refused although the user organizes %d matches", organized)
			}
		default:
			t.Fatalf("deactivation returned %d", deactivated)
		}
	}
}

func TestDeactivatedUserCannotFinishRequest(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	_, admin := signUpAdmin(t, api, db, "Admin")
	playerID, player := signUp(t, api, "Player")
	start := time.Now().Add(time.Hour)
	m := f.match(f.user(), "Arena", "Iasi", start, 100)

	for _, r := range []struct{ path, body string }{
		{signUpsPath(m.ID), `{"position":"field"}`},
		{"/api/matches", matchBody(start, start.Add(time.Hour), "100")},
	} {
		t.Run(r.path, func(t *testing.T) {
			tx := db.Begin()
			defer tx.Rollback()
			err := tx.Exec("UPDATE users SET deactivated_at = now(), token_version = token_version + 1 WHERE id = ?", playerID).Error
			if err != nil {
				t.Fatal(err)
			}
			code := make(chan int, 1)
			go func() { code <- request(api, "POST", r.path, r.body, player) }()
			select {
			case got := <-code:
				t.Fatalf("request did not wait for the deactivation: %d", got)
			case <-time.After(300 * time.Millisecond):
			}
			if err := tx.Commit().Error; err != nil {
				t.Fatal(err)
			}
			if got := <-code; got != 403 {
				t.Errorf("status %d, want 403", got)
			}
			callUser(t, api, "POST", userPath(playerID)+"/reactivate", "", admin)
			if err := db.Exec("UPDATE users SET token_version = 1 WHERE id = ?", playerID).Error; err != nil {
				t.Fatal(err)
			}
		})
	}
}
