package bootstrap

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"go-auth-service/internal/config"
	"go-auth-service/internal/database"
	"go-auth-service/internal/modules/auth"
	"go-auth-service/internal/modules/chat"
	"go-auth-service/internal/modules/expense"
	"go-auth-service/internal/modules/profile"
	"go-auth-service/internal/modules/trip"
	"go-auth-service/internal/repository"
	"go-auth-service/internal/shared/authn"
	sharedcache "go-auth-service/internal/shared/cache"
	sharedmiddleware "go-auth-service/internal/shared/middleware"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/gorm"
)

type App struct {
	Config *config.Config
	Logger *slog.Logger
	Router *gin.Engine
	DB     *gorm.DB
}

func New(cfg *config.Config) (*App, error) {
	logger := newLogger(cfg.LogLevel)
	gin.SetMode(gin.ReleaseMode)
	if strings.EqualFold(cfg.AppEnv, "development") {
		gin.SetMode(gin.DebugMode)
	}

	db, err := database.NewPostgres(cfg, logger)
	if err != nil {
		return nil, err
	}

	cache := sharedcache.NewNoop()
	if cfg.RedisAddr != "" {
		cache = sharedcache.NewRedis(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	}

	tokenManager := authn.NewTokenManager(cfg.AppName, cfg.AccessTokenSecret, cfg.RefreshTokenSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	userRepository := repository.NewGormUserRepository(db)
	refreshTokenRepository := repository.NewGormRefreshTokenRepository(db)
	tripRepository := repository.NewGormTripRepository(db)
	expenseRepository := repository.NewGormExpenseRepository(db)
	chatRepository := repository.NewGormChatRepository(db)

	authHandler := auth.NewHandler(auth.NewService(userRepository, refreshTokenRepository, tokenManager))
	profileHandler := profile.NewHandler(profile.NewService(userRepository, cache, cfg.UploadDir, cfg.BaseURL))
	tripHandler := trip.NewHandler(trip.NewService(tripRepository, userRepository, cache))
	expenseHandler := expense.NewHandler(expense.NewService(expenseRepository, tripRepository, userRepository, cache))
	chatHandler := chat.NewHandler(chat.NewService(chatRepository, tripRepository, userRepository))

	router := gin.New()
	router.MaxMultipartMemory = 8 << 20
	if len(cfg.TrustedProxyAddresses) == 0 {
		_ = router.SetTrustedProxies(nil)
	} else {
		_ = router.SetTrustedProxies(cfg.TrustedProxyAddresses)
	}

	router.Use(gin.Recovery())
	router.Use(sharedmiddleware.RequestID())
	router.Use(sharedmiddleware.Logging(logger))
	router.Use(sharedmiddleware.ErrorHandler(logger))
	router.Use(sharedmiddleware.RateLimit(cfg.RateLimitRequests, cfg.RateLimitWindow))
	if cfg.PrometheusEnabled {
		router.Use(sharedmiddleware.Metrics())
		router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}

	router.Static("/uploads", cfg.UploadDir)
	router.GET("/healthz", func(c *gin.Context) {
		if err := database.Health(c.Request.Context(), db); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := router.Group("/api/v1")
	authHandler.RegisterRoutes(v1.Group("/auth"))

	protected := v1.Group("")
	protected.Use(sharedmiddleware.Auth(tokenManager))
	profileHandler.RegisterRoutes(protected)
	tripHandler.RegisterRoutes(protected)
	expenseHandler.RegisterRoutes(protected)
	chatHandler.RegisterRoutes(protected)

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		return nil, err
	}

	return &App{Config: cfg, Logger: logger, Router: router, DB: db}, nil
}

func (a *App) Shutdown(ctx context.Context) error {
	sqlDB, err := a.DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}

func newLogger(level string) *slog.Logger {
	var slogLevel slog.Level
	switch strings.ToLower(level) {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slogLevel}))
}
