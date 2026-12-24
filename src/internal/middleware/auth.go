package middleware

import (
	"context"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/httpx"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

const userKey = "current_user"

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (*models.User, error)
}

// AuthRequired rejects requests without a valid "Authorization: Bearer <token>" header.
func AuthRequired(auth Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || token == "" {
			httpx.Error(c, apperror.Unauthorized("authentication required"))
			return
		}
		user, err := auth.Authenticate(c.Request.Context(), token)
		if err != nil {
			httpx.Error(c, err)
			return
		}
		c.Set(userKey, user)
		c.Next()
	}
}

// RequireRole must run after AuthRequired.
func RequireRole(roles ...models.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := CurrentUser(c)
		if user == nil {
			httpx.Error(c, apperror.Unauthorized("authentication required"))
			return
		}
		if !slices.Contains(roles, user.Role) {
			httpx.Error(c, apperror.Forbidden("insufficient permissions"))
			return
		}
		c.Next()
	}
}

// CurrentUser returns the authenticated user, or nil when AuthRequired did not run.
func CurrentUser(c *gin.Context) *models.User {
	user, _ := c.Value(userKey).(*models.User)
	return user
}
