package router

import (
	"context"
	"net/http"
	"time"

	jwtauth "fento-be/internal/common/auth"
	"fento-be/internal/features/auth"
	"fento-be/internal/features/user"
	"fento-be/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Deps holds everything the router needs to wire up features.
type Deps struct {
	DB        *gorm.DB
	Redis     *redis.Client
	AppEnv    string
	JWTSecret string
	JWTTTL    time.Duration
}

// New builds the Gin engine, mounts shared middleware, health checks, and
// every feature's routes under /api.
func New(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLogger())

	registerSystemRoutes(r, d)

	api := r.Group("/api")

	// Shared auth building blocks.
	tokens := jwtauth.NewManager(d.JWTSecret, d.JWTTTL)
	requireAuth := middleware.RequireAuth(tokens)

	// --- Wire features here. Each feature owns its model→repo→service→handler.
	userRepo := user.NewRepository(d.DB)

	userHandler := user.NewHandler(user.NewService(userRepo), middleware.UserID)
	userHandler.RegisterRoutes(api, requireAuth)

	authHandler := auth.NewHandler(auth.NewService(userRepo, tokens))
	authHandler.RegisterRoutes(api)

	return r
}

func registerSystemRoutes(r *gin.Engine, d Deps) {
	r.GET("/api", func(c *gin.Context) {
		c.String(http.StatusOK, "welcome to fento-API running on %s", d.AppEnv)
	})

	// Readiness check: verifies Postgres and Redis are reachable right now.
	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		status := gin.H{"status": "ok", "postgres": "ok", "redis": "ok"}
		code := http.StatusOK

		if sqlDB, err := d.DB.DB(); err != nil || sqlDB.PingContext(ctx) != nil {
			status["postgres"] = "down"
			status["status"] = "degraded"
			code = http.StatusServiceUnavailable
		}
		if err := d.Redis.Ping(ctx).Err(); err != nil {
			status["redis"] = "down"
			status["status"] = "degraded"
			code = http.StatusServiceUnavailable
		}

		c.JSON(code, status)
	})
}
