package main

import (
	"go-auth-service/internal/config"
	"go-auth-service/internal/database"
	"go-auth-service/internal/handler"
	"go-auth-service/internal/models"
	"go-auth-service/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {

	cfg := config.Load()

	db := database.NewPostgres(cfg)

	db.AutoMigrate(&models.User{}, &models.RefreshToken{})

	authService := service.NewAuthService(db, cfg.JWTSecret)

	authHandler := handler.NewAuthHandler(authService)

	r := gin.Default()

	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)
	r.POST("/logout", authHandler.Logout)

	r.Run(":8080")
}
