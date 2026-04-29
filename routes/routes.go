package routes

import (
	"url-shortener/handler"
	"url-shortener/middleware"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Auth   *handler.AuthHandler
	URL    *handler.URLHandler
	Health *handler.HealthHandler
}

func Register(r *gin.Engine, h Handlers, jwtSecret string) {
	r.GET("/health", h.Health.Health)

	r.POST("/register", h.Auth.Register)
	r.POST("/login", h.Auth.Login)

	// Public stats endpoint.
	r.GET("/stats/:shortCode", h.URL.Stats)

	auth := r.Group("/")
	auth.Use(middleware.JWTAuthMiddleware(jwtSecret))
	{
		auth.POST("/shorten", h.URL.Shorten)
		auth.GET("/urls", h.URL.ListUserURLs)
		auth.GET("/urls/:id", h.URL.GetUserURL)
		auth.PUT("/urls/:id", h.URL.UpdateUserURL)
		auth.DELETE("/urls/:id", h.URL.DeleteUserURL)
	}

	// Redirect must be registered last to avoid shadowing more specific routes.
	r.GET("/:shortCode", h.URL.Redirect)
}

