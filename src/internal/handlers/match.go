package handlers

import (
	"strconv"
	"time"
	_ "time/tzdata"

	"github.com/gin-gonic/gin"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/httpx"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/middleware"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/services"
)

type MatchHandler struct {
	matches  *services.MatchService
	auth     middleware.Authenticator
	location *time.Location
}

func NewMatchHandler(matches *services.MatchService, auth middleware.Authenticator) (*MatchHandler, error) {
	location, err := time.LoadLocation("Europe/Bucharest")
	if err != nil {
		return nil, err
	}
	return &MatchHandler{matches: matches, auth: auth, location: location}, nil
}

func (h *MatchHandler) Register(r gin.IRouter) {
	r.GET("/matches", middleware.AuthOptional(h.auth), h.list)
	r.GET("/matches/:id", middleware.AuthOptional(h.auth), h.get)
	r.GET("/cities", h.cities)

	member := r.Group("", middleware.AuthRequired(h.auth))
	member.POST("/matches", h.create)
	member.PATCH("/matches/:id", h.update)
	member.POST("/matches/:id/cancel", h.cancel)
	member.DELETE("/matches/:id", h.delete)
	member.GET("/users/me/matches", h.listMine)
	member.GET("/admin/matches", middleware.RequireRole(models.RoleAdmin), h.listAll)
}

type pageQuery struct {
	Page     int `form:"page,default=1" binding:"min=1,max=100000"`
	PageSize int `form:"page_size,default=20" binding:"min=1,max=100"`
}

func (p pageQuery) offset() int { return (p.Page - 1) * p.PageSize }

type matchListQuery struct {
	pageQuery
	Q         string `form:"q"`
	City      string `form:"city"`
	Date      string `form:"date" binding:"omitempty,datetime=2006-01-02"`
	Position  string `form:"position" binding:"omitempty,oneof=goalkeeper field"`
	Available bool   `form:"available"`
	Sort      string `form:"sort" binding:"omitempty,oneof=starts_at cost"`
	Order     string `form:"order" binding:"omitempty,oneof=asc desc"`
}

type adminMatchListQuery struct {
	matchListQuery
	State string `form:"state" binding:"omitempty,oneof=upcoming in_progress completed cancelled"`
}

type createMatchRequest struct {
	Venue      string             `json:"venue" binding:"required"`
	City       string             `json:"city" binding:"required"`
	StartsAt   *time.Time         `json:"starts_at" binding:"required"`
	EndsAt     *time.Time         `json:"ends_at" binding:"required"`
	Format     models.MatchFormat `json:"format" binding:"omitempty,oneof=5v5"`
	TotalPrice *int               `json:"total_price" binding:"required"`
}

type updateMatchRequest struct {
	Venue      *string    `json:"venue"`
	City       *string    `json:"city"`
	StartsAt   *time.Time `json:"starts_at"`
	EndsAt     *time.Time `json:"ends_at"`
	TotalPrice *int       `json:"total_price"`
}

type cancelMatchRequest struct {
	Reason string `json:"reason"`
}

func (h *MatchHandler) list(c *gin.Context) {
	var query matchListQuery
	if err := httpx.BindQuery(c, &query); err != nil {
		httpx.Error(c, err)
		return
	}
	filter, err := h.matchFilter(query)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	matches, total, err := h.matches.ListUpcoming(
		c.Request.Context(), middleware.CurrentUser(c), filter, query.PageSize, query.offset())
	respondMatchPage(c, query.pageQuery, matches, total, err)
}

func (h *MatchHandler) listAll(c *gin.Context) {
	var query adminMatchListQuery
	if err := httpx.BindQuery(c, &query); err != nil {
		httpx.Error(c, err)
		return
	}
	filter, err := h.matchFilter(query.matchListQuery)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	filter.State = models.MatchState(query.State)
	matches, total, err := h.matches.List(
		c.Request.Context(), middleware.CurrentUser(c), filter, query.PageSize, query.offset())
	respondMatchPage(c, query.pageQuery, matches, total, err)
}

func (h *MatchHandler) matchFilter(query matchListQuery) (repositories.MatchFilter, error) {
	filter := repositories.MatchFilter{
		Venue:     query.Q,
		City:      query.City,
		Position:  models.Position(query.Position),
		Available: query.Available,
		Sort:      repositories.MatchSort(query.Sort),
		Desc:      query.Order == "desc",
	}
	if query.Date != "" {
		day, err := time.ParseInLocation(time.DateOnly, query.Date, h.location)
		if err != nil {
			return filter, apperror.InvalidFields(map[string]string{"date": "is invalid"})
		}
		filter.From, filter.To = day, day.AddDate(0, 0, 1)
	}
	return filter, nil
}

func (h *MatchHandler) listMine(c *gin.Context) {
	var query pageQuery
	if err := httpx.BindQuery(c, &query); err != nil {
		httpx.Error(c, err)
		return
	}
	matches, total, err := h.matches.ListByOrganizer(
		c.Request.Context(), middleware.CurrentUser(c), query.PageSize, query.offset())
	respondMatchPage(c, query, matches, total, err)
}

func (h *MatchHandler) cities(c *gin.Context) {
	cities, err := h.matches.UpcomingCities(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, cities)
}

func (h *MatchHandler) get(c *gin.Context) {
	id, ok := matchID(c)
	if !ok {
		return
	}
	match, err := h.matches.Get(c.Request.Context(), middleware.CurrentUser(c), id)
	respondMatch(c, match, err)
}

func (h *MatchHandler) create(c *gin.Context) {
	var req createMatchRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.Error(c, err)
		return
	}
	if req.Format == "" {
		req.Format = models.Format5v5
	}
	match, err := h.matches.Create(c.Request.Context(), middleware.CurrentUser(c), services.NewMatch{
		Venue:      req.Venue,
		City:       req.City,
		StartsAt:   *req.StartsAt,
		EndsAt:     *req.EndsAt,
		Format:     req.Format,
		TotalPrice: *req.TotalPrice,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, newMatchResponse(match, time.Now()))
}

func (h *MatchHandler) update(c *gin.Context) {
	id, ok := matchID(c)
	if !ok {
		return
	}
	var req updateMatchRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.Error(c, err)
		return
	}
	match, err := h.matches.Update(c.Request.Context(), middleware.CurrentUser(c), id, services.MatchChanges(req))
	respondMatch(c, match, err)
}

func (h *MatchHandler) cancel(c *gin.Context) {
	id, ok := matchID(c)
	if !ok {
		return
	}
	var req cancelMatchRequest
	if err := httpx.BindOptionalJSON(c, &req); err != nil {
		httpx.Error(c, err)
		return
	}
	match, err := h.matches.Cancel(c.Request.Context(), middleware.CurrentUser(c), id, req.Reason)
	respondMatch(c, match, err)
}

func (h *MatchHandler) delete(c *gin.Context) {
	id, ok := matchID(c)
	if !ok {
		return
	}
	if err := h.matches.Delete(c.Request.Context(), middleware.CurrentUser(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func matchID(c *gin.Context) (uint64, bool) {
	return pathID(c, "id", "match not found")
}

func pathID(c *gin.Context, param, notFound string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(param), 10, 63)
	if err != nil {
		httpx.Error(c, apperror.NotFound(notFound))
		return 0, false
	}
	return id, true
}
