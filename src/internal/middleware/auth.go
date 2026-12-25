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

func AuthRequired(auth Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c)
		if token == "" {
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

func AuthOptional(auth Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		if token := bearerToken(c); token != "" {
			user, err := auth.Authenticate(c.Request.Context(), token)
			switch {
			case err == nil:
				c.Set(userKey, user)
			case apperror.As(err).Kind != apperror.KindUnauthorized:
				httpx.Error(c, err)
				return
			}
		}
		c.Next()
	}
}

func bearerToken(c *gin.Context) string {
	scheme, token, _ := strings.Cut(c.GetHeader("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return token
}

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

func CurrentUser(c *gin.Context) *models.User {
	user, _ := c.Value(userKey).(*models.User)
	return user
}
