package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/middleware"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

type fakeAuth struct{}

func (fakeAuth) Authenticate(_ context.Context, token string) (*models.User, error) {
	switch role := models.Role(token); role {
	case models.RoleMember, models.RoleAdmin:
		return &models.User{Role: role}, nil
	}
	if token == "broken-database" {
		return nil, errors.New("database is down")
	}
	return nil, apperror.Unauthorized("invalid token")
}

func TestRequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	r.GET("/admin", middleware.AuthRequired(fakeAuth{}), middleware.RequireRole(models.RoleAdmin), ok)
	r.GET("/misconfigured", middleware.RequireRole(models.RoleAdmin), ok)

	tests := []struct {
		name, path, header string
		want               int
	}{
		{"admin", "/admin", "Bearer admin", 200},
		{"scheme is case-insensitive", "/admin", "bearer admin", 200},
		{"member", "/admin", "Bearer member", 403},
		{"invalid token", "/admin", "Bearer nope", 401},
		{"no header", "/admin", "", 401},
		{"other scheme", "/admin", "Basic admin", 401},
		{"RequireRole without AuthRequired", "/misconfigured", "Bearer admin", 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			req.Header.Set("Authorization", tt.header)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

func TestAuthOptional(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", middleware.AuthOptional(fakeAuth{}), func(c *gin.Context) {
		if user := middleware.CurrentUser(c); user != nil {
			c.String(http.StatusOK, string(user.Role))
			return
		}
		c.String(http.StatusOK, "guest")
	})

	tests := []struct {
		header, wantBody string
		want             int
	}{
		{"Bearer member", "member", 200},
		{"", "guest", 200},
		{"Bearer nope", "guest", 200},
		{"Basic member", "guest", 200},
		{"Bearer broken-database", "", 500},
	}
	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set("Authorization", tt.header)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tt.want || (tt.want == 200 && rec.Body.String() != tt.wantBody) {
				t.Errorf("got %d %q, want %d %q", rec.Code, rec.Body, tt.want, tt.wantBody)
			}
		})
	}
}
