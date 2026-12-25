package handlers

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/httpx"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/middleware"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/services"
)

type RegistrationHandler struct {
	registrations *services.RegistrationService
	auth          middleware.Authenticator
}

func NewRegistrationHandler(registrations *services.RegistrationService, auth middleware.Authenticator) *RegistrationHandler {
	return &RegistrationHandler{registrations: registrations, auth: auth}
}

func (h *RegistrationHandler) Register(r gin.IRouter) {
	r.GET("/matches/:id/registrations", middleware.AuthOptional(h.auth), h.list)

	member := r.Group("", middleware.AuthRequired(h.auth))
	member.POST("/matches/:id/registrations", h.join)
	member.DELETE("/matches/:id/registrations/me", h.withdraw)
	member.DELETE("/matches/:id/registrations/:userId", middleware.RequireRole(models.RoleAdmin), h.remove)
	member.GET("/users/me/registrations", h.listMine)
}

type joinMatchRequest struct {
	Position models.Position `json:"position" binding:"required,oneof=goalkeeper field"`
}

type playerResponse struct {
	ID        uint64  `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

type registrationResponse struct {
	ID            uint64                    `json:"id"`
	User          *playerResponse           `json:"user"` // null when the viewer may not see it
	Position      models.Position           `json:"position"`
	Status        models.RegistrationStatus `json:"status"`
	WaitlistPlace *int                      `json:"waitlist_place"`
	CreatedAt     time.Time                 `json:"created_at"`
}

func newRegistrationResponse(r *models.RegistrationDetails) registrationResponse {
	res := registrationResponse{
		ID:            r.ID,
		Position:      r.Position,
		Status:        r.Status,
		WaitlistPlace: r.WaitlistPlace,
		CreatedAt:     r.CreatedAt,
	}
	if r.UserVisible {
		res.User = &playerResponse{ID: r.UserID, Name: r.UserName, AvatarURL: avatarURL(r.UserAvatar)}
	}
	return res
}

func (h *RegistrationHandler) join(c *gin.Context) {
	id, ok := matchID(c)
	if !ok {
		return
	}
	var req joinMatchRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.Error(c, err)
		return
	}
	registration, err := h.registrations.Join(c.Request.Context(), middleware.CurrentUser(c), id, req.Position)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, newRegistrationResponse(registration))
}

func (h *RegistrationHandler) withdraw(c *gin.Context) {
	id, ok := matchID(c)
	if !ok {
		return
	}
	h.withdrawPlayer(c, id, middleware.CurrentUser(c).ID)
}

func (h *RegistrationHandler) remove(c *gin.Context) {
	id, ok := matchID(c)
	if !ok {
		return
	}
	playerID, ok := pathID(c, "userId", "user not found")
	if !ok {
		return
	}
	h.withdrawPlayer(c, id, playerID)
}

func (h *RegistrationHandler) withdrawPlayer(c *gin.Context, matchID, playerID uint64) {
	if err := h.registrations.Withdraw(c.Request.Context(), matchID, playerID); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *RegistrationHandler) list(c *gin.Context) {
	id, ok := matchID(c)
	if !ok {
		return
	}
	registrations, err := h.registrations.ListByMatch(c.Request.Context(), middleware.CurrentUser(c), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	items := make([]registrationResponse, len(registrations))
	for i := range registrations {
		items[i] = newRegistrationResponse(&registrations[i])
	}
	httpx.OK(c, items)
}

func (h *RegistrationHandler) listMine(c *gin.Context) {
	var query pageQuery
	if err := httpx.BindQuery(c, &query); err != nil {
		httpx.Error(c, err)
		return
	}
	matches, total, err := h.registrations.ListMatches(
		c.Request.Context(), middleware.CurrentUser(c), query.PageSize, query.offset())
	respondMatchPage(c, query, matches, total, err)
}
