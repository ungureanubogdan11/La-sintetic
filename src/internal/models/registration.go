package models

import "time"

type RegistrationStatus string

const (
	RegistrationConfirmed  RegistrationStatus = "confirmed"
	RegistrationWaitlisted RegistrationStatus = "waitlisted"
	RegistrationWithdrawn  RegistrationStatus = "withdrawn"
)

type Registration struct {
	ID        uint64             `gorm:"primaryKey"`
	MatchID   uint64             `gorm:"not null"`
	UserID    uint64             `gorm:"not null"`
	Position  Position           `gorm:"type:player_position;not null"`
	Status    RegistrationStatus `gorm:"type:registration_status;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type RegistrationDetails struct {
	Registration
	UserName      string
	UserAvatar    *string
	UserVisible   bool
	WaitlistPlace *int
}
