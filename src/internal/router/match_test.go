package router_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
)

type slots struct{ Total, Free int }

type matchJSON struct {
	ID        uint64 `json:"id"`
	Organizer struct {
		ID   uint64 `json:"id"`
		Name string `json:"name"`
	} `json:"organizer"`
	Venue      string    `json:"venue"`
	City       string    `json:"city"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
	Format     string    `json:"format"`
	TotalPrice int       `json:"total_price"`
	State      string    `json:"state"`
	Slots      struct{ Goalkeeper, Field slots }
	Confirmed  int `json:"confirmed"`
	Waitlisted int `json:"waitlisted"`

	CostPerPlayer *int    `json:"cost_per_player"`
	CancelReason  *string `json:"cancel_reason"`

	MyRegistration *registrationJSON `json:"my_registration"`
}

type matchPage struct {
	Data []matchJSON `json:"data"`
	Meta struct {
		Page       int `json:"page"`
		PageSize   int `json:"page_size"`
		Total      int `json:"total"`
		TotalPages int `json:"total_pages"`
	} `json:"meta"`
}

func callMatch(t *testing.T, api http.Handler, method, path, body, token string, wantStatus int) matchJSON {
	t.Helper()
	var res struct{ Data matchJSON }
	raw := send(t, api, method, path, body, token, wantStatus)
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatalf("%v; body: %s", err, raw)
	}
	return res.Data
}

func listMatches(t *testing.T, api http.Handler, path, token string) matchPage {
	t.Helper()
	var res matchPage
	raw := send(t, api, "GET", path, "", token, 200)
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatalf("%v; body: %s", err, raw)
	}
	return res
}

func venues(p matchPage) string {
	names := make([]string, len(p.Data))
	for i, m := range p.Data {
		names[i] = m.Venue
	}
	return strings.Join(names, ",")
}

type fixture struct {
	t     *testing.T
	db    *gorm.DB
	users int
}

func (f *fixture) insert(row any) {
	f.t.Helper()
	if err := f.db.Create(row).Error; err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) user() uint64 {
	f.t.Helper()
	f.users++
	u := &models.User{Name: "Player", Email: fmt.Sprintf("player%d@example.com", f.users), PasswordHash: "x"}
	f.insert(u)
	return u.ID
}

func (f *fixture) match(organizer uint64, venue, city string, startsAt time.Time, price int) *models.Match {
	f.t.Helper()
	m := &models.Match{
		OrganizerID: organizer, Venue: venue, City: city, StartsAt: startsAt, EndsAt: startsAt.Add(time.Hour),
		Format: models.Format5v5, TotalPrice: price, Status: models.MatchScheduled,
	}
	f.insert(m)
	return m
}

func (f *fixture) signUps(match *models.Match, n int, position models.Position, status models.RegistrationStatus) {
	f.t.Helper()
	for range n {
		f.insert(&models.Registration{MatchID: match.ID, UserID: f.user(), Position: position, Status: status})
	}
}

func signUp(t *testing.T, api http.Handler, name string) (uint64, string) {
	t.Helper()
	res := call(t, api, "POST", "/api/auth/register",
		fmt.Sprintf(`{"name":%q,"email":"%s@example.com","password":"parola123"}`, name, strings.ToLower(name)), "", 201)
	return res.Data.User.ID, res.Data.Token
}

func matchBody(startsAt, endsAt time.Time, price string) string {
	return fmt.Sprintf(`{"venue":"Arena","city":"Iasi","starts_at":%q,"ends_at":%q,"total_price":%s}`,
		startsAt.Format(time.RFC3339), endsAt.Format(time.RFC3339), price)
}

func matchPath(id uint64) string { return fmt.Sprintf("/api/matches/%d", id) }

func TestCreateMatch(t *testing.T) {
	api, _ := newAPI(t)
	anaID, ana := signUp(t, api, "Ana")
	start := time.Now().Add(48 * time.Hour).Truncate(time.Second)

	body := fmt.Sprintf(`{"venue":"  Arena   Nord ","city":"Iași","starts_at":%q,"ends_at":%q,"total_price":30000}`,
		start.In(time.FixedZone("", 2*60*60)).Format(time.RFC3339), start.Add(time.Hour).UTC().Format(time.RFC3339))
	send(t, api, "POST", "/api/matches", body, "", 401)
	created := callMatch(t, api, "POST", "/api/matches", body, ana, 201)

	if created.Organizer.ID != anaID || created.Organizer.Name != "Ana" {
		t.Errorf("organizer = %+v", created.Organizer)
	}
	if created.Venue != "Arena Nord" || created.City != "Iași" || created.TotalPrice != 30000 || created.Format != "5v5" {
		t.Errorf("unexpected match: %+v", created)
	}
	if !created.StartsAt.Equal(start) || !created.EndsAt.Equal(start.Add(time.Hour)) {
		t.Errorf("times = %s - %s, want start %s", created.StartsAt, created.EndsAt, start)
	}
	if created.State != "upcoming" || created.CostPerPlayer != nil || created.Confirmed != 0 {
		t.Errorf("unexpected state: %+v", created)
	}
	if created.Slots.Goalkeeper != (slots{2, 2}) || created.Slots.Field != (slots{8, 8}) {
		t.Errorf("slots = %+v", created.Slots)
	}

	if got := callMatch(t, api, "GET", matchPath(created.ID), "", "", 200); got.ID != created.ID {
		t.Errorf("GET returned match %d, want %d", got.ID, created.ID)
	}
	send(t, api, "GET", matchPath(created.ID+1), "", "", 404)
	send(t, api, "GET", "/api/matches/abc", "", "", 404)
}

func TestCreateMatchValidation(t *testing.T) {
	api, _ := newAPI(t)
	_, ana := signUp(t, api, "Ana")
	start := time.Now().Add(24 * time.Hour)
	end := start.Add(time.Hour)
	valid := matchBody(start, end, "30000")

	tests := []struct {
		name, body, field string
	}{
		{"missing venue", strings.Replace(valid, `"venue"`, `"x"`, 1), "venue"},
		{"blank venue", strings.Replace(valid, `Arena`, `  `, 1), "venue"},
		{"venue too long", strings.Replace(valid, `Arena`, strings.Repeat("ă", 151), 1), "venue"},
		{"NUL in city", strings.Replace(valid, `Iasi`, `Ia\u0000si`, 1), "city"},
		{"missing start", strings.Replace(valid, `"starts_at"`, `"x"`, 1), "starts_at"},
		{"start in the past", matchBody(time.Now().Add(-time.Minute), end.Add(-24*time.Hour), "30000"), "starts_at"},
		{"end equals start", matchBody(start, start, "30000"), "ends_at"},
		{"end before start", matchBody(start, start.Add(-time.Hour), "30000"), "ends_at"},
		{"over 6 hours", matchBody(start, start.Add(6*time.Hour+time.Minute), "30000"), "ends_at"},
		{"missing price", strings.Replace(valid, `"total_price"`, `"x"`, 1), "total_price"},
		{"price zero", matchBody(start, end, "0"), "total_price"},
		{"price under 1 leu", matchBody(start, end, "99"), "total_price"},
		{"price over 10000 lei", matchBody(start, end, "1000001"), "total_price"},
		{"price with decimals", matchBody(start, end, "300.5"), "total_price"},
		{"unknown format", strings.Replace(valid, `{`, `{"format":"7v7",`, 1), "format"},
		{"time without timezone", strings.Replace(valid, start.Format(time.RFC3339), "2030-01-01T20:00:00", 1), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := call(t, api, "POST", "/api/matches", tt.body, ana, 400)
			if tt.field != "" && (len(res.Error.Details) != 1 || res.Error.Details[tt.field] == "") {
				t.Errorf("details = %v, want only %q", res.Error.Details, tt.field)
			}
		})
	}

	for _, body := range []string{
		matchBody(start, start.Add(6*time.Hour), "100"),
		matchBody(start, end, "1000000"),
	} {
		send(t, api, "POST", "/api/matches", body, ana, 201)
	}
}

func TestMatchSlotsAndCost(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 30000)
	f.signUps(m, 2, models.PositionGoalkeeper, models.RegistrationConfirmed)
	f.signUps(m, 1, models.PositionGoalkeeper, models.RegistrationWaitlisted)
	f.signUps(m, 1, models.PositionField, models.RegistrationWithdrawn)

	tests := []struct {
		addField, wantConfirmed, wantFreeField, wantCost int
	}{
		{0, 2, 8, 15000},
		{5, 7, 3, 4286}, // 4285.71 rounded up
		{1, 8, 2, 3750},
		{2, 10, 0, 3000},
	}
	for _, tt := range tests {
		f.signUps(m, tt.addField, models.PositionField, models.RegistrationConfirmed)
		got := callMatch(t, api, "GET", matchPath(m.ID), "", "", 200)
		if got.Confirmed != tt.wantConfirmed || got.Waitlisted != 1 ||
			got.Slots.Goalkeeper != (slots{2, 0}) || got.Slots.Field != (slots{8, tt.wantFreeField}) {
			t.Errorf("with %d confirmed: %+v", tt.wantConfirmed, got)
		}
		if got.CostPerPlayer == nil || *got.CostPerPlayer != tt.wantCost {
			t.Errorf("with %d confirmed: cost = %v, want %d", tt.wantConfirmed, got.CostPerPlayer, tt.wantCost)
		}
	}
}

func TestMatchPermissions(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	anaID, ana := signUp(t, api, "Ana")
	_, dan := signUp(t, api, "Dan")
	adminID, admin := signUp(t, api, "Admin")
	if err := db.Model(&models.User{}).Where("id = ?", adminID).Update("role", models.RoleAdmin).Error; err != nil {
		t.Fatal(err)
	}

	actions := []struct {
		name, method, suffix, body string
		okStatus                   int
	}{
		{"edit", "PATCH", "", `{"venue":"Other"}`, 200},
		{"cancel", "POST", "/cancel", "", 200},
		{"delete", "DELETE", "", "", 204},
	}
	for _, a := range actions {
		t.Run(a.name, func(t *testing.T) {
			for _, who := range []struct {
				name, token string
				want        int
			}{{"guest", "", 401}, {"other member", dan, 403}, {"organizer", ana, a.okStatus}, {"admin", admin, a.okStatus}} {
				m := f.match(anaID, "Arena", "Iasi", time.Now().Add(time.Hour), 30000)
				t.Run(who.name, func(t *testing.T) {
					send(t, api, a.method, matchPath(m.ID)+a.suffix, a.body, who.token, who.want)
				})
			}
			send(t, api, a.method, "/api/matches/999999"+a.suffix, a.body, ana, 404)
		})
	}
}

func TestUpdateMatch(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	anaID, ana := signUp(t, api, "Ana")
	start := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	m := f.match(anaID, "Arena", "Iasi", start, 30000)
	f.signUps(m, 3, models.PositionField, models.RegistrationConfirmed)
	path := matchPath(m.ID)

	got := callMatch(t, api, "PATCH", path, `{"total_price":24000}`, ana, 200)
	if got.TotalPrice != 24000 || *got.CostPerPlayer != 8000 || got.Venue != "Arena" || !got.StartsAt.Equal(start) {
		t.Errorf("price change: %+v", got)
	}

	later := start.Add(2 * time.Hour)
	res := call(t, api, "PATCH", path, fmt.Sprintf(`{"starts_at":%q}`, later.Format(time.RFC3339)), ana, 400)
	if res.Error.Details["ends_at"] == "" {
		t.Errorf("details = %v, want ends_at", res.Error.Details)
	}
	got = callMatch(t, api, "PATCH", path, fmt.Sprintf(`{"starts_at":%q,"ends_at":%q}`,
		later.Format(time.RFC3339), later.Add(time.Hour).Format(time.RFC3339)), ana, 200)
	if !got.StartsAt.Equal(later) {
		t.Errorf("starts_at = %s, want %s", got.StartsAt, later)
	}
	send(t, api, "PATCH", path, `{"venue":"  "}`, ana, 400)

	started := f.match(anaID, "Started", "Iasi", time.Now().Add(-10*time.Minute), 30000)
	send(t, api, "PATCH", matchPath(started.ID), `{"venue":"X"}`, ana, 409)
	send(t, api, "POST", matchPath(started.ID)+"/cancel", "", ana, 409)
}

func TestCancelMatch(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	anaID, ana := signUp(t, api, "Ana")
	m := f.match(anaID, "Arena", "Iasi", time.Now().Add(time.Hour), 30000)
	f.signUps(m, 2, models.PositionField, models.RegistrationConfirmed)
	path := matchPath(m.ID)

	send(t, api, "POST", path+"/cancel", `{"reason":"`+strings.Repeat("a", 501)+`"}`, ana, 400)
	send(t, api, "POST", path+"/cancel", `{"reason":`, ana, 400)
	got := callMatch(t, api, "POST", path+"/cancel", `{"reason":" ploaie "}`, ana, 200)
	if got.State != "cancelled" || got.CancelReason == nil || *got.CancelReason != "ploaie" || got.Confirmed != 2 {
		t.Errorf("after cancel: %+v", got)
	}

	send(t, api, "POST", path+"/cancel", "", ana, 409)
	send(t, api, "PATCH", path, `{"venue":"X"}`, ana, 409)
	if p := listMatches(t, api, "/api/matches", ""); len(p.Data) != 0 {
		t.Errorf("cancelled match is still listed: %s", venues(p))
	}
	if got := callMatch(t, api, "GET", path, "", "", 200); got.State != "cancelled" {
		t.Errorf("state = %q", got.State)
	}
}

func TestDeleteMatchWithSignUps(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	anaID, ana := signUp(t, api, "Ana")
	adminID, admin := signUp(t, api, "Admin")
	db.Model(&models.User{}).Where("id = ?", adminID).Update("role", models.RoleAdmin)

	for _, status := range []models.RegistrationStatus{models.RegistrationConfirmed, models.RegistrationWaitlisted} {
		m := f.match(anaID, "Arena", "Iasi", time.Now().Add(time.Hour), 30000)
		f.signUps(m, 1, models.PositionField, status)
		send(t, api, "DELETE", matchPath(m.ID), "", ana, 409)
		send(t, api, "DELETE", matchPath(m.ID), "", admin, 204)
		send(t, api, "GET", matchPath(m.ID), "", "", 404)
	}

	withdrawn := f.match(anaID, "Arena", "Iasi", time.Now().Add(time.Hour), 30000)
	f.signUps(withdrawn, 1, models.PositionField, models.RegistrationWithdrawn)
	send(t, api, "DELETE", matchPath(withdrawn.ID), "", ana, 204)
}

func TestListMatches(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	owner := f.user()

	bucharest, err := time.LoadLocation("Europe/Bucharest")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().In(bucharest)
	day := time.Date(now.Year(), now.Month(), now.Day()+10, 0, 0, 0, 0, bucharest)

	a := f.match(owner, "A 100%", "Iași", day, 10000)
	b := f.match(owner, "B_Arena", "iași", day.Add(24*time.Hour-time.Minute), 50000)
	c := f.match(owner, "C Arena", "Cluj", day.AddDate(0, 0, 1), 9000)
	f.match(owner, "D", "Brașov", day.AddDate(0, 0, 2), 100)
	f.signUps(a, 2, models.PositionField, models.RegistrationConfirmed)
	f.signUps(b, 2, models.PositionGoalkeeper, models.RegistrationConfirmed)
	f.signUps(b, 8, models.PositionField, models.RegistrationConfirmed)
	f.signUps(b, 1, models.PositionField, models.RegistrationWaitlisted)
	f.signUps(c, 2, models.PositionGoalkeeper, models.RegistrationConfirmed)

	f.match(owner, "Past", "Oradea", time.Now().Add(-3*time.Hour), 100)
	f.match(owner, "Running", "Oradea", time.Now().Add(-10*time.Minute), 100)
	cancelled := f.match(owner, "Cancelled", "Oradea", day, 100)
	if err := db.Model(cancelled).Updates(map[string]any{"status": "cancelled", "cancelled_at": time.Now()}).Error; err != nil {
		t.Fatal(err)
	}

	const all = "A 100%,B_Arena,C Arena,D"
	tests := []struct {
		name  string
		query url.Values
		want  string
	}{
		{"default", nil, all},
		{"venue", url.Values{"q": {"arena"}}, "B_Arena,C Arena"},
		{"venue percent is literal", url.Values{"q": {"%"}}, "A 100%"},
		{"venue underscore is literal", url.Values{"q": {"_"}}, "B_Arena"},
		{"venue backslash is literal", url.Values{"q": {`\`}}, ""},
		{"city ignores case", url.Values{"city": {"IAȘI"}}, "A 100%,B_Arena"},
		{"Romanian day", url.Values{"date": {day.Format(time.DateOnly)}}, "A 100%,B_Arena"},
		{"free goalkeeper slot", url.Values{"position": {"goalkeeper"}}, "A 100%,D"},
		{"free field slot", url.Values{"position": {"field"}}, "A 100%,C Arena,D"},
		{"available", url.Values{"available": {"true"}}, "A 100%,C Arena,D"},
		{"combined", url.Values{"city": {"iași"}, "available": {"true"}}, "A 100%"},
		{"start descending", url.Values{"order": {"desc"}}, "D,C Arena,B_Arena,A 100%"},
		{"cost ascending", url.Values{"sort": {"cost"}}, "C Arena,A 100%,B_Arena,D"}, // 45, 50 and 50 lei, none
		{"cost descending", url.Values{"sort": {"cost"}, "order": {"desc"}}, "A 100%,B_Arena,C Arena,D"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := listMatches(t, api, "/api/matches?"+tt.query.Encode(), "")
			if got := venues(p); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if p.Meta.Total != len(p.Data) {
				t.Errorf("total = %d, want %d", p.Meta.Total, len(p.Data))
			}
		})
	}

	t.Run("paging", func(t *testing.T) {
		first := listMatches(t, api, "/api/matches?page_size=3", "")
		second := listMatches(t, api, "/api/matches?page_size=3&page=2", "")
		if got := venues(first) + "," + venues(second); got != all {
			t.Errorf("pages contain %q, want %q", got, all)
		}
		if m := second.Meta; m.Page != 2 || m.PageSize != 3 || m.Total != 4 || m.TotalPages != 2 {
			t.Errorf("meta = %+v", m)
		}
		if raw := send(t, api, "GET", "/api/matches?page=9", "", "", 200); !strings.Contains(raw, `"data":[]`) {
			t.Errorf("empty page = %s, want an empty array", raw)
		}
	})

	t.Run("invalid parameters", func(t *testing.T) {
		for _, query := range []string{
			"page=0", "page=-1", "page=x", "page_size=101", "page_size=0", "date=24.12.2026", "date=2026-02-30",
			"position=striker", "sort=venue", "order=up", "available=maybe", "q=%00", "q=%ff", "city=%00",
			"q=" + strings.Repeat("a", 151),
		} {
			send(t, api, "GET", "/api/matches?"+query, "", "", 400)
		}
	})

	t.Run("cities", func(t *testing.T) {
		var res struct{ Data []string }
		if err := json.Unmarshal([]byte(send(t, api, "GET", "/api/cities", "", "", 200)), &res); err != nil {
			t.Fatal(err)
		}
		if len(res.Data) != 3 || !slices.Contains(res.Data, "Cluj") || !slices.Contains(res.Data, "Brașov") {
			t.Errorf("cities = %v, want Brașov, Cluj and Iași once", res.Data)
		}
	})
}

func TestListMatchesSQLInjection(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	owner := f.user()
	const quoted = `O'Neil"); DROP TABLE matches; --`
	f.match(owner, "Arena", "Cluj", time.Now().Add(time.Hour), 100)
	f.match(owner, quoted, quoted, time.Now().Add(2*time.Hour), 100)

	attacks := []string{
		`' OR 1=1 --`,
		`') OR 1=1 --`,
		`%' OR '1'='1`,
		`\' OR 1=1 --`,
		`' UNION SELECT * FROM users --`,
		`'; DROP TABLE registrations; --`,
		`1; DROP TABLE registrations`,
		`starts_at; DROP TABLE registrations; --`,
	}
	for _, attack := range attacks {
		for _, param := range []string{"q", "city"} {
			p := listMatches(t, api, "/api/matches?"+url.Values{param: {attack}}.Encode(), "")
			if len(p.Data) != 0 || p.Meta.Total != 0 {
				t.Errorf("%s=%s returned %q, want nothing", param, attack, venues(p))
			}
		}
		for _, param := range []string{"sort", "order", "position", "date", "available", "page", "page_size"} {
			send(t, api, "GET", "/api/matches?"+url.Values{param: {attack}}.Encode(), "", "", 400)
		}
		send(t, api, "GET", "/api/matches/"+url.PathEscape(attack), "", "", 404)
	}

	for _, param := range []string{"q", "city"} {
		p := listMatches(t, api, "/api/matches?"+url.Values{param: {quoted}}.Encode(), "")
		if got := venues(p); got != quoted {
			t.Errorf("%s=%s returned %q, want the match with that text", param, quoted, got)
		}
	}
	if got := listMatches(t, api, "/api/matches", "").Meta.Total; got != 2 {
		t.Errorf("%d matches left, want 2", got)
	}
}

func TestListMyMatches(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	anaID, ana := signUp(t, api, "Ana")
	f.match(anaID, "Past", "Iasi", time.Now().Add(-3*time.Hour), 100)
	f.match(anaID, "Running", "Iasi", time.Now().Add(-10*time.Minute), 100)
	future := f.match(anaID, "Future", "Iasi", time.Now().Add(time.Hour), 100)
	f.match(f.user(), "Someone else's", "Iasi", time.Now().Add(time.Hour), 100)
	send(t, api, "POST", matchPath(future.ID)+"/cancel", "", ana, 200)

	send(t, api, "GET", "/api/users/me/matches", "", "", 401)
	p := listMatches(t, api, "/api/users/me/matches", ana)
	if got := venues(p); got != "Future,Running,Past" {
		t.Fatalf("got %q", got)
	}
	states := []string{p.Data[0].State, p.Data[1].State, p.Data[2].State}
	if want := []string{"cancelled", "in_progress", "completed"}; !slices.Equal(states, want) {
		t.Errorf("states = %v, want %v", states, want)
	}
}

func TestDeleteBlocksConcurrentSignUp(t *testing.T) {
	_, db := newAPI(t)
	f := &fixture{t: t, db: db}
	m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 100)
	player := f.user()

	signedUp := make(chan error, 1)
	err := repositories.NewMatchRepository(db).Delete(context.Background(), m.ID, func(*models.Match, int64) error {
		go func() {
			signedUp <- db.Create(&models.Registration{
				MatchID: m.ID, UserID: player, Position: models.PositionField, Status: models.RegistrationConfirmed,
			}).Error
		}()
		select {
		case err := <-signedUp:
			t.Errorf("sign-up finished while the match was locked: %v", err)
			signedUp <- err
		case <-time.After(300 * time.Millisecond):
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-signedUp; err == nil {
		t.Error("sign-up succeeded for a deleted match")
	}
}
