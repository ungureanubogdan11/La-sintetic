package models

import "time"

type MatchFormat string

const Format5v5 MatchFormat = "5v5"

type Slots struct {
	Goalkeeper int
	Field      int
}

func (s Slots) For(position Position) int {
	if position == PositionGoalkeeper {
		return s.Goalkeeper
	}
	return s.Field
}

var FormatSlots = map[MatchFormat]Slots{
	Format5v5: {Goalkeeper: 2, Field: 8},
}

type MatchStatus string

const (
	MatchScheduled MatchStatus = "scheduled"
	MatchCancelled MatchStatus = "cancelled"
)

type MatchState string

const (
	StateUpcoming   MatchState = "upcoming"
	StateInProgress MatchState = "in_progress"
	StateCompleted  MatchState = "completed"
	StateCancelled  MatchState = "cancelled"
)

type Match struct {
	ID           uint64      `gorm:"primaryKey"`
	OrganizerID  uint64      `gorm:"not null"`
	Venue        string      `gorm:"not null"`
	City         string      `gorm:"not null"`
	StartsAt     time.Time   `gorm:"not null"`
	EndsAt       time.Time   `gorm:"not null"`
	Format       MatchFormat `gorm:"type:match_format;not null"`
	TotalPrice   int         `gorm:"not null"` // whole field, in bani
	Status       MatchStatus `gorm:"type:match_status;not null"`
	CancelledAt  *time.Time
	CancelReason *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (m *Match) State(now time.Time) MatchState {
	switch {
	case m.Status == MatchCancelled:
		return StateCancelled
	case now.Before(m.StartsAt):
		return StateUpcoming
	case now.Before(m.EndsAt):
		return StateInProgress
	default:
		return StateCompleted
	}
}

type MatchDetails struct {
	Match
	OrganizerName        string
	OrganizerVisible     bool
	ConfirmedGoalkeepers int
	ConfirmedField       int
	Waitlisted           int

	MyPosition      *Position
	MyStatus        *RegistrationStatus
	MyWaitlistPlace *int
}

func (m *MatchDetails) Confirmed() int { return m.ConfirmedGoalkeepers + m.ConfirmedField }

func (m *MatchDetails) CostPerPlayer() *int {
	players := m.Confirmed()
	if players == 0 {
		return nil
	}
	cost := (m.TotalPrice + players - 1) / players
	return &cost
}
