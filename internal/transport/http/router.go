package http

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/bookease/bookease/internal/service"
	"github.com/bookease/bookease/internal/transport/http/handler"
	"github.com/bookease/bookease/internal/transport/http/middleware"
)

func NewRouter(log *slog.Logger, auth *service.AuthService, healthCheck func() error) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), requestLogger(log))

	r.GET("/healthz", func(c *gin.Context) {
		if err := healthCheck(); err != nil {
			c.JSON(503, gin.H{"status": "unhealthy", "error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})

	authHandler := handler.NewAuthHandler(auth)

	v1 := r.Group("/api/v1")
	{
		a := v1.Group("/auth")
		a.POST("/register", authHandler.Register)
		a.POST("/login", authHandler.Login)
		a.POST("/refresh", authHandler.Refresh)
		a.POST("/logout", authHandler.Logout)

		authed := v1.Group("", middleware.Auth(auth))
		authed.GET("/users/me", authHandler.Me)

		admin := authed.Group("/admin", middleware.RequireRole("admin"))
		admin.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"pong": true}) })
	}

	return r
}

func requestLogger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		attrs := []any{
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"ip", c.ClientIP(),
		}
		for _, e := range c.Errors {
			attrs = append(attrs, "error", e.Error())
		}
		log.Info("request", attrs...)
	}
}
