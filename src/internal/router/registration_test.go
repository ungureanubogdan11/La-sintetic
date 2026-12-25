package router_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

type registrationJSON struct {
	User struct {
		ID   uint64 `json:"id"`
		Name string `json:"name"`
	} `json:"user"`
	Position      string `json:"position"`
	Status        string `json:"status"`
	WaitlistPlace *int   `json:"waitlist_place"`
}

func (r registrationJSON) String() string {
	if r.WaitlistPlace == nil {
		return r.Position + " " + r.Status
	}
	return fmt.Sprintf("%s %s %d", r.Position, r.Status, *r.WaitlistPlace)
}

func signUpsPath(matchID uint64) string { return matchPath(matchID) + "/registrations" }

func join(t *testing.T, api http.Handler, matchID uint64, position, token string) registrationJSON {
	t.Helper()
	raw := send(t, api, "POST", signUpsPath(matchID), fmt.Sprintf(`{"position":%q}`, position), token, 201)
	var res struct{ Data registrationJSON }
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatalf("%v; body: %s", err, raw)
	}
	return res.Data
}

func withdraw(t *testing.T, api http.Handler, matchID uint64, token string) {
	t.Helper()
	send(t, api, "DELETE", signUpsPath(matchID)+"/me", "", token, 204)
}

func mySignUp(t *testing.T, api http.Handler, matchID uint64, token string) string {
	t.Helper()
	m := callMatch(t, api, "GET", matchPath(matchID), "", token, 200)
	if m.MyRegistration == nil {
		return "none"
	}
	return m.MyRegistration.String()
}

func expectSignUp(t *testing.T, api http.Handler, matchID uint64, token, want string) {
	t.Helper()
	if got := mySignUp(t, api, matchID, token); got != want {
		t.Errorf("my sign-up = %q, want %q", got, want)
	}
}

func countSignUps(t *testing.T, db *gorm.DB, matchID uint64, status models.RegistrationStatus) int64 {
	t.Helper()
	var n int64
	err := db.Model(&models.Registration{}).Where("match_id = ? AND status = ?", matchID, status).Count(&n).Error
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestJoinMatch(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	anaID, ana := signUp(t, api, "Ana")
	_, mihai := signUp(t, api, "Mihai")
	m := f.match(anaID, "Arena", "Iasi", time.Now().Add(time.Hour), 10000)

	got := join(t, api, m.ID, "goalkeeper", ana)
	if got.String() != "goalkeeper confirmed" || got.User.ID != anaID || got.User.Name != "Ana" {
		t.Errorf("organizer's sign-up = %+v", got)
	}
	join(t, api, m.ID, "field", mihai)

	match := callMatch(t, api, "GET", matchPath(m.ID), "", "", 200)
	if match.Confirmed != 2 || match.Slots.Goalkeeper.Free != 1 || match.Slots.Field.Free != 7 {
		t.Errorf("after two sign-ups: %+v", match)
	}
	if match.CostPerPlayer == nil || *match.CostPerPlayer != 5000 {
		t.Errorf("cost = %v, want 5000", match.CostPerPlayer)
	}

	t.Run("my_registration", func(t *testing.T) {
		expectSignUp(t, api, m.ID, ana, "goalkeeper confirmed")
		expectSignUp(t, api, m.ID, mihai, "field confirmed")
		expectSignUp(t, api, m.ID, "", "none")
		expectSignUp(t, api, m.ID, "expired-or-broken", "none")

		if p := listMatches(t, api, "/api/matches", mihai); len(p.Data) != 1 || p.Data[0].MyRegistration == nil {
			t.Errorf("list for a player = %+v, want my_registration", p.Data)
		}
		if p := listMatches(t, api, "/api/matches", ""); len(p.Data) != 1 || p.Data[0].MyRegistration != nil {
			t.Errorf("list for a guest = %+v, want no my_registration", p.Data)
		}
		updated := callMatch(t, api, "PATCH", matchPath(m.ID), `{"total_price":12000}`, ana, 200)
		if updated.MyRegistration == nil {
			t.Error("my_registration is missing after an update")
		}
	})

	t.Run("twice", func(t *testing.T) {
		send(t, api, "POST", signUpsPath(m.ID), `{"position":"goalkeeper"}`, ana, 409)
		send(t, api, "POST", signUpsPath(m.ID), `{"position":"field"}`, ana, 409)
	})

	t.Run("invalid", func(t *testing.T) {
		for _, body := range []string{``, `{}`, `{"position":""}`, `{"position":"striker"}`, `{"position":1}`} {
			send(t, api, "POST", signUpsPath(m.ID), body, ana, 400)
		}
		send(t, api, "POST", signUpsPath(m.ID+100), `{"position":"field"}`, ana, 404)
		send(t, api, "POST", "/api/matches/x/registrations", `{"position":"field"}`, ana, 404)
		send(t, api, "POST", signUpsPath(m.ID), `{"position":"field"}`, "", 401)
	})
}

func TestSignUpsCloseAtStart(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	anaID, ana := signUp(t, api, "Ana")
	owner := f.user()

	cancelled := f.match(owner, "Cancelled", "Iasi", time.Now().Add(time.Hour), 100)
	err := db.Model(cancelled).Updates(map[string]any{"status": models.MatchCancelled, "cancelled_at": time.Now()}).Error
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []*models.Match{
		cancelled,
		f.match(owner, "Running", "Iasi", time.Now().Add(-10*time.Minute), 100),
		f.match(owner, "Past", "Iasi", time.Now().Add(-3*time.Hour), 100),
	} {
		t.Run(m.Venue, func(t *testing.T) {
			send(t, api, "POST", signUpsPath(m.ID), `{"position":"field"}`, ana, 409)
			f.insert(&models.Registration{
				MatchID: m.ID, UserID: anaID, Position: models.PositionField, Status: models.RegistrationConfirmed,
			})
			send(t, api, "DELETE", signUpsPath(m.ID)+"/me", "", ana, 409)
			expectSignUp(t, api, m.ID, ana, "field confirmed")
		})
	}
}

func TestWaitlist(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 9000)
	f.signUps(m, 6, models.PositionField, models.RegistrationConfirmed)
	f.signUps(m, 1, models.PositionGoalkeeper, models.RegistrationConfirmed)

	_, first := signUp(t, api, "First")
	_, second := signUp(t, api, "Second")
	_, keeper := signUp(t, api, "Keeper")
	_, ana := signUp(t, api, "Ana")
	_, mihai := signUp(t, api, "Mihai")
	_, ioana := signUp(t, api, "Ioana")
	_, waitingKeeper := signUp(t, api, "WaitingKeeper")

	for _, step := range []struct{ token, position, want string }{
		{first, "field", "field confirmed"},
		{second, "field", "field confirmed"},
		{ana, "field", "field waitlisted 1"},
		{keeper, "goalkeeper", "goalkeeper confirmed"},
		{waitingKeeper, "goalkeeper", "goalkeeper waitlisted 1"},
		{mihai, "field", "field waitlisted 2"},
		{ioana, "field", "field waitlisted 3"},
	} {
		if got := join(t, api, m.ID, step.position, step.token).String(); got != step.want {
			t.Fatalf("got %q, want %q", got, step.want)
		}
	}

	withdraw(t, api, m.ID, mihai)
	expectSignUp(t, api, m.ID, ana, "field waitlisted 1")
	expectSignUp(t, api, m.ID, ioana, "field waitlisted 2")

	withdraw(t, api, m.ID, keeper)
	expectSignUp(t, api, m.ID, waitingKeeper, "goalkeeper confirmed")
	expectSignUp(t, api, m.ID, ana, "field waitlisted 1")

	withdraw(t, api, m.ID, ana)
	if got := join(t, api, m.ID, "field", ana).String(); got != "field waitlisted 2" {
		t.Errorf("Ana joined again as %q, want the end of the line", got)
	}

	withdraw(t, api, m.ID, first)
	expectSignUp(t, api, m.ID, first, "none")
	expectSignUp(t, api, m.ID, ioana, "field confirmed")
	expectSignUp(t, api, m.ID, ana, "field waitlisted 1")

	match := callMatch(t, api, "GET", matchPath(m.ID), "", "", 200)
	if match.Confirmed != 10 || match.Waitlisted != 1 || *match.CostPerPlayer != 900 {
		t.Errorf("at the end: %+v", match)
	}
	if n := countSignUps(t, db, m.ID, models.RegistrationWithdrawn); n != 4 {
		t.Errorf("%d withdrawn rows kept, want 4", n)
	}

	send(t, api, "DELETE", signUpsPath(m.ID)+"/me", "", first, 404)
	send(t, api, "DELETE", signUpsPath(m.ID+100)+"/me", "", first, 404)
	send(t, api, "DELETE", signUpsPath(m.ID)+"/me", "", "", 401)
}

func TestListParticipants(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 100)
	_, ana := signUp(t, api, "Ana")
	_, mihai := signUp(t, api, "Mihai")

	if raw := send(t, api, "GET", signUpsPath(m.ID), "", ana, 200); !strings.Contains(raw, `"data":[]`) {
		t.Errorf("no sign-ups = %s, want an empty array", raw)
	}

	join(t, api, m.ID, "field", mihai)
	f.signUps(m, 7, models.PositionField, models.RegistrationConfirmed)
	f.signUps(m, 1, models.PositionField, models.RegistrationWaitlisted)
	f.signUps(m, 1, models.PositionField, models.RegistrationWithdrawn)
	f.signUps(m, 1, models.PositionGoalkeeper, models.RegistrationConfirmed)
	join(t, api, m.ID, "field", ana)

	raw := send(t, api, "GET", signUpsPath(m.ID), "", ana, 200)
	var res struct{ Data []registrationJSON }
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(res.Data))
	for i, r := range res.Data {
		got[i] = r.User.Name + " " + r.String()
	}
	want := []string{"Player goalkeeper confirmed", "Mihai field confirmed"}
	for range 7 {
		want = append(want, "Player field confirmed")
	}
	want = append(want, "Player field waitlisted 1", "Ana field waitlisted 2")
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if strings.Contains(raw, "@example.com") {
		t.Errorf("e-mail addresses are exposed: %s", raw)
	}

	if guest := send(t, api, "GET", signUpsPath(m.ID), "", "", 200); guest != raw {
		t.Errorf("guests see %s, want %s", guest, raw)
	}
	send(t, api, "GET", signUpsPath(m.ID+100), "", ana, 404)
}

func TestListMySignUps(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	anaID, ana := signUp(t, api, "Ana")
	owner := f.user()
	signedUp := func(venue string, startsIn time.Duration, status models.RegistrationStatus) *models.Match {
		m := f.match(owner, venue, "Iasi", time.Now().Add(startsIn), 100)
		f.insert(&models.Registration{MatchID: m.ID, UserID: anaID, Position: models.PositionField, Status: status})
		return m
	}
	signedUp("Past", -3*time.Hour, models.RegistrationConfirmed)
	signedUp("Future", 2*time.Hour, models.RegistrationWaitlisted)
	signedUp("Left", time.Hour, models.RegistrationWithdrawn)
	cancelled := signedUp("Cancelled", time.Hour, models.RegistrationConfirmed)
	err := db.Model(cancelled).Updates(map[string]any{"status": models.MatchCancelled, "cancelled_at": time.Now()}).Error
	if err != nil {
		t.Fatal(err)
	}
	f.match(anaID, "Only organized", "Iasi", time.Now().Add(time.Hour), 100)
	f.signUps(f.match(owner, "Someone else's", "Iasi", time.Now().Add(time.Hour), 100),
		1, models.PositionField, models.RegistrationConfirmed)

	p := listMatches(t, api, "/api/users/me/registrations", ana)
	if got := venues(p); got != "Future,Cancelled,Past" || p.Meta.Total != 3 {
		t.Fatalf("got %q, total %d", got, p.Meta.Total)
	}
	if mine := p.Data[0].MyRegistration; mine == nil || mine.String() != "field waitlisted 1" {
		t.Errorf("my_registration = %v", mine)
	}
	if p := listMatches(t, api, "/api/users/me/registrations?page=2&page_size=2", ana); venues(p) != "Past" {
		t.Errorf("second page = %q", venues(p))
	}
	send(t, api, "GET", "/api/users/me/registrations", "", "", 401)
	send(t, api, "GET", "/api/users/me/registrations?page=0", "", ana, 400)
}

func sendAll(api http.Handler, method, path, body string, tokens []string) map[int]int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	start := make(chan struct{})
	for _, token := range tokens {
		wg.Go(func() {
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			<-start
			api.ServeHTTP(rec, req)
			mu.Lock()
			defer mu.Unlock()
			codes[rec.Code]++
		})
	}
	close(start)
	wg.Wait()
	return codes
}

func TestConcurrentSignUps(t *testing.T) {
	api, db := newAPI(t)
	f := &fixture{t: t, db: db}
	tokens := make([]string, 11)
	for i := range tokens {
		_, tokens[i] = signUp(t, api, fmt.Sprintf("Racer%d", i))
	}
	const body = `{"position":"field"}`

	t.Run("last slot", func(t *testing.T) {
		m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 100)
		f.signUps(m, 7, models.PositionField, models.RegistrationConfirmed)
		if codes := sendAll(api, "POST", signUpsPath(m.ID), body, tokens); codes[201] != len(tokens) {
			t.Fatalf("status codes = %v, want only 201", codes)
		}
		if n := countSignUps(t, db, m.ID, models.RegistrationConfirmed); n != 8 {
			t.Errorf("%d confirmed, want 8", n)
		}
		if n := countSignUps(t, db, m.ID, models.RegistrationWaitlisted); n != 10 {
			t.Errorf("%d waitlisted, want 10", n)
		}
	})

	t.Run("withdrawals", func(t *testing.T) {
		m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 100)
		sendAll(api, "POST", signUpsPath(m.ID), body, tokens[:8])
		f.signUps(m, 10, models.PositionField, models.RegistrationWaitlisted)
		if codes := sendAll(api, "DELETE", signUpsPath(m.ID)+"/me", "", tokens[:8]); codes[204] != 8 {
			t.Fatalf("status codes = %v, want only 204", codes)
		}
		if n := countSignUps(t, db, m.ID, models.RegistrationConfirmed); n != 8 {
			t.Errorf("%d confirmed, want 8", n)
		}
		if n := countSignUps(t, db, m.ID, models.RegistrationWaitlisted); n != 2 {
			t.Errorf("%d waitlisted, want 2", n)
		}
	})

	t.Run("same player", func(t *testing.T) {
		m := f.match(f.user(), "Arena", "Iasi", time.Now().Add(time.Hour), 100)
		same := slices.Repeat(tokens[:1], 5)
		if codes := sendAll(api, "POST", signUpsPath(m.ID), body, same); codes[201] != 1 || codes[409] != 4 {
			t.Errorf("status codes = %v, want one 201 and four 409", codes)
		}
	})
}
