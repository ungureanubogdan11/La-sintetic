package handlers

import (
	"time"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

type accountResponse struct {
	ID        uint64      `json:"id"`
	Name      string      `json:"name"`
	Email     string      `json:"email"`
	Role      models.Role `json:"role"`
	AvatarURL *string     `json:"avatar_url"`
	IsPublic  bool        `json:"is_public"`
	CreatedAt time.Time   `json:"created_at"`
}

func newAccountResponse(u *models.User) accountResponse {
	return accountResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Role:      u.Role,
		AvatarURL: avatarURL(u.AvatarFile),
		IsPublic:  u.IsPublic,
		CreatedAt: u.CreatedAt,
	}
}

type profileResponse struct {
	ID          uint64     `json:"id"`
	Name        string     `json:"name"`
	AvatarURL   *string    `json:"avatar_url"`
	CreatedAt   *time.Time `json:"created_at"`
	Deactivated bool       `json:"deactivated"`
}

func newProfileResponse(u *models.User) profileResponse {
	if u.DeactivatedAt != nil {
		return profileResponse{ID: u.ID, Name: u.Name, Deactivated: true}
	}
	return profileResponse{ID: u.ID, Name: u.Name, AvatarURL: avatarURL(u.AvatarFile), CreatedAt: &u.CreatedAt}
}

func avatarURL(file *string) *string {
	if file == nil {
		return nil
	}
	url := "/api/avatars/" + *file
	return &url
}
