package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/config"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/handlers"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/httpx"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/middleware"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/services"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/storage"
)

func New(cfg config.Config, db *gorm.DB) (*gin.Engine, error) {
	users := repositories.NewUserRepository(db)
	files, err := storage.New(cfg.S3)
	if err != nil {
		return nil, err
	}

	auth, err := services.NewAuthService(users, cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		return nil, err
	}
	matchRepo := repositories.NewMatchRepository(db)
	matches, err := handlers.NewMatchHandler(services.NewMatchService(matchRepo), auth)
	if err != nil {
		return nil, err
	}
	registrations := services.NewRegistrationService(repositories.NewRegistrationRepository(db), matchRepo)

	r := gin.New()
	r.Use(gin.Logger(), middleware.Recovery())
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) { httpx.Error(c, apperror.NotFound("route not found")) })
	r.NoMethod(func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusMethodNotAllowed, gin.H{"error": httpx.ErrorBody{
			Code: "method_not_allowed", Message: "method not allowed",
		}})
	})

	api := r.Group("/api")
	handlers.NewHealthHandler(db).Register(api)
	handlers.NewAuthHandler(auth).Register(api)
	matches.Register(api)
	handlers.NewRegistrationHandler(registrations, auth).Register(api)
	handlers.NewProfileHandler(services.NewProfileService(users, files), auth).Register(api)
	handlers.NewAdminUserHandler(services.NewUserService(users), auth).Register(api)

	return r, nil
}
