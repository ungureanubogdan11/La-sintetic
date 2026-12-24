package handlers

import (
	"time"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

type accountResponse struct {
	ID                uint64           `json:"id"`
	Name              string           `json:"name"`
	Email             string           `json:"email"`
	Role              models.Role      `json:"role"`
	Bio               *string          `json:"bio"`
	AvatarURL         *string          `json:"avatar_url"`
	PreferredPosition *models.Position `json:"preferred_position"`
	IsPublic          bool             `json:"is_public"`
	CreatedAt         time.Time        `json:"created_at"`
}

func newAccountResponse(u *models.User) accountResponse {
	return accountResponse{
		ID:                u.ID,
		Name:              u.Name,
		Email:             u.Email,
		Role:              u.Role,
		Bio:               u.Bio,
		AvatarURL:         u.AvatarURL,
		PreferredPosition: u.PreferredPosition,
		IsPublic:          u.IsPublic,
		CreatedAt:         u.CreatedAt,
	}
}
