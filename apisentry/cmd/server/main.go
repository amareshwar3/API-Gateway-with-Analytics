package main

import (
	"log"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
	"github.com/amareshwar3/apisentry/internal/config"
	"github.com/amareshwar3/apisentry/internal/database"
	"github.com/amareshwar3/apisentry/internal/handlers"
	"github.com/amareshwar3/apisentry/internal/middleware"
	"github.com/amareshwar3/apisentry/internal/repository"
	"github.com/amareshwar3/apisentry/internal/services"
)

func main() {

	cfg := config.LoadConfig()

	db := database.NewPostgres(cfg.DBUrl)
	redisClient := database.NewRedis(cfg.RedisAddr)

	userRepo := repository.NewUserRepository(db)
	authService := services.NewAuthService(userRepo, cfg.JWTSecret)
	authHandler := handlers.NewAuthHandler(authService)

	log.Println("Infrastructure ready")

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge: 12 * time.Hour,
	}))


	apiKeyRepo := repository.NewAPIKeyRepository(db)
	apiKeyService := services.NewAPIKeyService(apiKeyRepo)
	apiKeyHandler := handlers.NewAPIKeyHandler(apiKeyService)

	analyticsRepo := repository.NewAnalyticsRepository(db)
	analyticsService := services.NewAnalyticsService(analyticsRepo)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService)


	// Public Routes
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	// Protected Routes
	protected := r.Group("/api")
	protected.Use(middleware.JWTMiddleware(cfg.JWTSecret))
	{
		protected.GET("/profile", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"user_id": c.GetString("user_id"),
				"role":    c.GetString("role"),
			})
		})
		protected.POST("/api-keys", apiKeyHandler.Create)
		protected.GET("/analytics", analyticsHandler.GetUserAnalytics)
		protected.GET("/api-keys", apiKeyHandler.List)
		protected.DELETE("/api-keys/:id", apiKeyHandler.Delete)
		protected.PUT("/api-keys/:id/rate-limit", apiKeyHandler.UpdateRate)
	}


	// Admin Route
	admin := r.Group("/admin")
	admin.Use(
		middleware.JWTMiddleware(cfg.JWTSecret),
		middleware.RequireRole("ADMIN"),
	)
	{
		admin.GET("/dashboard", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "admin dashboard"})
		})
		admin.GET("/analytics", analyticsHandler.GetGlobalAnalytics)

	}

	gateway := r.Group("/gateway")
	gateway.Use(
		middleware.APIKeyMiddleware(apiKeyRepo),
		middleware.RateLimitMiddleware(redisClient),
		middleware.LoggingMiddleware(db),
	)
	{
		gateway.GET("/data", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "protected data",
			})
		})
	}



	r.Run(":" + cfg.AppPort)

	_ = redisClient
}