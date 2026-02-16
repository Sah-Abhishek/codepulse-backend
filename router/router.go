// Package router handles the router of the application
package router

import (
	"time"

	"codepulse-backend/handlers"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB, h *handlers.Handler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		SkipPaths: []string{"/health"},
	}))
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:    []string{"Content-Type", "Authorization"},
		MaxAge:          12 * time.Hour,
	}))

	api := r.Group("/api")
	{
		api.POST("/heartbeat", h.Heartbeat)
		api.POST("/heartbeats", h.BatchHeartbeat)
		api.GET("/today", h.Today)
		api.GET("/stats", h.Stats)
		api.GET("projects", h.Projects)
		api.GET("/weekly", h.Weekly)
		api.POST("/rebuild", h.Rebuild)
	}

	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(503, gin.H{"status": "unhealthy", "error": err.Error()})
			return
		}

		if err := sqlDB.Ping(); err != nil {
			c.JSON(503, gin.H{"status": "unhealthy", "error": err.Error()})
			return
		}

		c.JSON(200, gin.H{"status": "healthy"})
	})

	return r
}
