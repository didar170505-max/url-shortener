package main

import (
	"log"

	"url-shortener/config"
	"url-shortener/handler"
	"url-shortener/models"
	"url-shortener/repository"
	"url-shortener/routes"
	"url-shortener/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	db, err := config.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("db error: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.URL{}, &models.FavoriteURL{}); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	userRepo := repository.NewGormUserRepository(db)
	urlRepo := repository.NewGormURLRepository(db)
	favURLRepo := repository.NewGormFavoriteURLRepository(db)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiresIn, cfg.PasswordBcryptCost)
	urlSvc := service.NewURLService(urlRepo, cfg.BaseURL, cfg.ShortCodeLength, cfg.ShortCodeMaxTries)
	favURLSvc := service.NewFavoriteURLService(favURLRepo, urlRepo)

	authHandler := handler.NewAuthHandler(authSvc)
	urlHandler := handler.NewURLHandler(urlSvc)
	favURLHandler := handler.NewFavoriteURLHandler(favURLSvc)
	healthHandler := handler.NewHealthHandler()

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	routes.Register(r, routes.Handlers{
		Auth:   authHandler,
		URL:    urlHandler,
		FavURL: favURLHandler,
		Health: healthHandler,
	}, cfg.JWTSecret)

	addr := ":" + cfg.Port
	log.Printf("listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

