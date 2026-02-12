package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/memoryplan/backend/internal/config"
	"github.com/memoryplan/backend/internal/handler"
	"github.com/memoryplan/backend/internal/repository"
	"github.com/memoryplan/backend/internal/router"
	"github.com/memoryplan/backend/internal/service"
)

func main() {
	godotenv.Load()

	cfg := config.Load()

	db, err := repository.NewDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Repositories
	userRepo := repository.NewUserRepository(db)
	planRepo := repository.NewPlanRepository(db)
	subRepo := repository.NewSubscriptionRepository(db)
	quotaRepo := repository.NewQuotaRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)

	// Services
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	planService := service.NewPlanService(planRepo)
	subService := service.NewSubscriptionService(subRepo, planRepo, quotaRepo, paymentRepo)

	// Handlers
	authHandler := handler.NewAuthHandler(authService)
	planHandler := handler.NewPlanHandler(planService)
	subHandler := handler.NewSubscriptionHandler(subService)
	webhookHandler := handler.NewWebhookHandler(subService)

	// Router
	r := router.Setup(authHandler, planHandler, subHandler, webhookHandler, authService, cfg.RateLimit)

	log.Printf("MemoryPlan API server starting on :%s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
