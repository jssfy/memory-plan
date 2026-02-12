package router

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/memoryplan/backend/internal/handler"
	"github.com/memoryplan/backend/internal/middleware"
	"github.com/memoryplan/backend/internal/service"
)

func Setup(
	authHandler *handler.AuthHandler,
	planHandler *handler.PlanHandler,
	subHandler *handler.SubscriptionHandler,
	webhookHandler *handler.WebhookHandler,
	authService *service.AuthService,
	rateLimit int,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	rl := middleware.NewRateLimiter(rateLimit, time.Minute)
	r.Use(rl.Middleware())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		// Auth (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Plans (public read, protected write)
		plans := api.Group("/plans")
		{
			plans.GET("", planHandler.ListPlans)
			plans.GET("/:id", planHandler.GetPlan)

			protected := plans.Group("")
			protected.Use(middleware.AuthRequired(authService))
			{
				protected.POST("", planHandler.CreatePlan)
				protected.PUT("/:id", planHandler.UpdatePlan)
				protected.DELETE("/:id", planHandler.DeletePlan)
			}
		}

		// Subscriptions (protected)
		subs := api.Group("/subscriptions")
		subs.Use(middleware.AuthRequired(authService))
		{
			subs.POST("", subHandler.Subscribe)
			subs.GET("/current", subHandler.GetCurrent)
			subs.POST("/cancel", subHandler.Cancel)
			subs.GET("/history", subHandler.ListHistory)
		}

		// Quota Usage (protected)
		quota := api.Group("/quota")
		quota.Use(middleware.AuthRequired(authService))
		{
			quota.POST("/record", subHandler.RecordUsage)
			quota.GET("/usage", subHandler.GetQuotaUsage)
		}

		// Webhooks (public - in production would be verified with signature)
		webhooks := api.Group("/webhooks")
		{
			webhooks.POST("/payment", webhookHandler.HandlePayment)
		}
	}

	return r
}
