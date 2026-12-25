package handlers

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/httpx"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/middleware"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/services"
)

type AdminUserHandler struct {
	users *services.UserService
	auth  middleware.Authenticator
}

func NewAdminUserHandler(users *services.UserService, auth middleware.Authenticator) *AdminUserHandler {
	return &AdminUserHandler{users: users, auth: auth}
}

func (h *AdminUserHandler) Register(r gin.IRouter) {
	g := r.Group("/admin/users", middleware.AuthRequired(h.auth), middleware.RequireRole(models.RoleAdmin))
	g.GET("", h.list)
	g.PATCH("/:id", h.update)
	g.POST("/:id/deactivate", h.deactivate)
	g.POST("/:id/reactivate", h.reactivate)
}

type userListQuery struct {
	pageQuery
	Q      string `form:"q"`
	Role   string `form:"role" binding:"omitempty,oneof=member admin"`
	Active *bool  `form:"active"`
	Sort   string `form:"sort" binding:"omitempty,oneof=name created_at"`
	Order  string `form:"order" binding:"omitempty,oneof=asc desc"`
}

type updateUserRequest struct {
	Name  *string      `json:"name"`
	Email *string      `json:"email" binding:"omitnil,email,max=255"`
	Role  *models.Role `json:"role" binding:"omitnil,oneof=member admin"`
}

type adminUserResponse struct {
	accountResponse
	DeactivatedAt *time.Time `json:"deactivated_at"`
}

func newAdminUserResponse(u *models.User) adminUserResponse {
	return adminUserResponse{accountResponse: newAccountResponse(u), DeactivatedAt: u.DeactivatedAt}
}

func (h *AdminUserHandler) list(c *gin.Context) {
	var query userListQuery
	if err := httpx.BindQuery(c, &query); err != nil {
		httpx.Error(c, err)
		return
	}
	users, total, err := h.users.List(c.Request.Context(), repositories.UserFilter{
		Query:  query.Q,
		Role:   models.Role(query.Role),
		Active: query.Active,
		Sort:   repositories.UserSort(query.Sort),
		Desc:   query.Order == "desc",
	}, query.PageSize, query.offset())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	items := make([]adminUserResponse, len(users))
	for i := range users {
		items[i] = newAdminUserResponse(&users[i])
	}
	httpx.Page(c, items, httpx.NewPageMeta(query.Page, query.PageSize, total))
}

func (h *AdminUserHandler) update(c *gin.Context) {
	id, ok := pathID(c, "id", "user not found")
	if !ok {
		return
	}
	var req updateUserRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.Error(c, err)
		return
	}
	user, err := h.users.Update(c.Request.Context(), middleware.CurrentUser(c), id, services.AccountChanges(req))
	respondAdminUser(c, user, err)
}

func (h *AdminUserHandler) deactivate(c *gin.Context) {
	id, ok := pathID(c, "id", "user not found")
	if !ok {
		return
	}
	user, err := h.users.Deactivate(c.Request.Context(), middleware.CurrentUser(c), id)
	respondAdminUser(c, user, err)
}

func (h *AdminUserHandler) reactivate(c *gin.Context) {
	id, ok := pathID(c, "id", "user not found")
	if !ok {
		return
	}
	user, err := h.users.Reactivate(c.Request.Context(), id)
	respondAdminUser(c, user, err)
}

func respondAdminUser(c *gin.Context, user *models.User, err error) {
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, newAdminUserResponse(user))
}
