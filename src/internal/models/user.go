package models

import "time"

type Role string

const (
	RoleMember Role = "member"
	RoleAdmin  Role = "admin"
)

type Position string

const (
	PositionGoalkeeper Position = "goalkeeper"
	PositionField      Position = "field"
)

type User struct {
	ID            uint64  `gorm:"primaryKey"`
	Name          string  `gorm:"not null"`
	Email         string  `gorm:"not null"`
	PasswordHash  string  `gorm:"not null"`
	Role          Role    `gorm:"type:user_role;not null;default:member"`
	AvatarFile    *string `gorm:"column:avatar_url"`
	IsPublic      bool    `gorm:"not null;default:true"`
	TokenVersion  int     `gorm:"not null;default:1"`
	DeactivatedAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type UserProfile struct {
	User
	Visible bool
}
