package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/httpx"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/middleware"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/services"
)

const maxPictureBytes = 5 << 20

type ProfileHandler struct {
	profiles *services.ProfileService
	auth     middleware.Authenticator
}

func NewProfileHandler(profiles *services.ProfileService, auth middleware.Authenticator) *ProfileHandler {
	return &ProfileHandler{profiles: profiles, auth: auth}
}

func (h *ProfileHandler) Register(r gin.IRouter) {
	r.GET("/users/:id", middleware.AuthOptional(h.auth), h.get)
	r.GET("/avatars/:file", h.avatar)

	me := r.Group("/users/me", middleware.AuthRequired(h.auth))
	me.PATCH("", h.update)
	me.PUT("/avatar", h.setAvatar)
	me.DELETE("/avatar", h.removeAvatar)
}

type updateProfileRequest struct {
	Name            *string `json:"name"`
	Email           *string `json:"email" binding:"omitnil,email,max=255"`
	IsPublic        *bool   `json:"is_public"`
	CurrentPassword string  `json:"current_password"`
}

func (h *ProfileHandler) get(c *gin.Context) {
	id, ok := pathID(c, "id", "user not found")
	if !ok {
		return
	}
	user, err := h.profiles.Get(c.Request.Context(), middleware.CurrentUser(c), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, newProfileResponse(user))
}

func (h *ProfileHandler) update(c *gin.Context) {
	var req updateProfileRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.Error(c, err)
		return
	}
	user, err := h.profiles.Update(c.Request.Context(), middleware.CurrentUser(c).ID, services.ProfileChanges(req))
	respondAccount(c, user, err)
}

func (h *ProfileHandler) setAvatar(c *gin.Context) {
	upload, err := httpx.ReadBody(c, maxPictureBytes)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	user, err := h.profiles.SetAvatar(c.Request.Context(), middleware.CurrentUser(c).ID, upload)
	respondAccount(c, user, err)
}

func (h *ProfileHandler) removeAvatar(c *gin.Context) {
	user, err := h.profiles.RemoveAvatar(c.Request.Context(), middleware.CurrentUser(c).ID)
	respondAccount(c, user, err)
}

func (h *ProfileHandler) avatar(c *gin.Context) {
	data, err := h.profiles.Avatar(c.Request.Context(), c.Param("file"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "image/jpeg", data)
}

func respondAccount(c *gin.Context, user *models.User, err error) {
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, newAccountResponse(user))
}
