package handlers

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/httpx"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

type slotsResponse struct {
	Total int `json:"total"`
	Free  int `json:"free"`
}

type myRegistrationResponse struct {
	Position      models.Position           `json:"position"`
	Status        models.RegistrationStatus `json:"status"`
	WaitlistPlace *int                      `json:"waitlist_place"`
}

type organizerResponse struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type matchResponse struct {
	ID         uint64             `json:"id"`
	Organizer  *organizerResponse `json:"organizer"` // null when the viewer may not see it
	Venue      string             `json:"venue"`
	City       string             `json:"city"`
	StartsAt   time.Time          `json:"starts_at"`
	EndsAt     time.Time          `json:"ends_at"`
	Format     models.MatchFormat `json:"format"`
	TotalPrice int                `json:"total_price"`
	State      models.MatchState  `json:"state"`
	Slots      struct {
		Goalkeeper slotsResponse `json:"goalkeeper"`
		Field      slotsResponse `json:"field"`
	} `json:"slots"`
	Confirmed     int        `json:"confirmed"`
	Waitlisted    int        `json:"waitlisted"`
	CostPerPlayer *int       `json:"cost_per_player"`
	CancelledAt   *time.Time `json:"cancelled_at"`
	CancelReason  *string    `json:"cancel_reason"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	MyRegistration *myRegistrationResponse `json:"my_registration"`
}

func newMatchResponse(m *models.MatchDetails, now time.Time) matchResponse {
	slots := models.FormatSlots[m.Format]
	res := matchResponse{
		ID:            m.ID,
		Venue:         m.Venue,
		City:          m.City,
		StartsAt:      m.StartsAt,
		EndsAt:        m.EndsAt,
		Format:        m.Format,
		TotalPrice:    m.TotalPrice,
		State:         m.State(now),
		Confirmed:     m.Confirmed(),
		Waitlisted:    m.Waitlisted,
		CostPerPlayer: m.CostPerPlayer(),
		CancelledAt:   m.CancelledAt,
		CancelReason:  m.CancelReason,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
	}
	if m.OrganizerVisible {
		res.Organizer = &organizerResponse{ID: m.OrganizerID, Name: m.OrganizerName}
	}
	res.Slots.Goalkeeper = slotsResponse{Total: slots.Goalkeeper, Free: max(0, slots.Goalkeeper-m.ConfirmedGoalkeepers)}
	res.Slots.Field = slotsResponse{Total: slots.Field, Free: max(0, slots.Field-m.ConfirmedField)}
	if m.MyPosition != nil && m.MyStatus != nil {
		res.MyRegistration = &myRegistrationResponse{
			Position: *m.MyPosition, Status: *m.MyStatus, WaitlistPlace: m.MyWaitlistPlace,
		}
	}
	return res
}

func respondMatch(c *gin.Context, match *models.MatchDetails, err error) {
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, newMatchResponse(match, time.Now()))
}

func respondMatchPage(c *gin.Context, p pageQuery, matches []models.MatchDetails, total int64, err error) {
	if err != nil {
		httpx.Error(c, err)
		return
	}
	now := time.Now()
	items := make([]matchResponse, len(matches))
	for i := range matches {
		items[i] = newMatchResponse(&matches[i], now)
	}
	httpx.Page(c, items, httpx.NewPageMeta(p.Page, p.PageSize, total))
}
