package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/ko4garM/CW_DEVOPS/internal/config"
	"github.com/ko4garM/CW_DEVOPS/internal/database"
	"github.com/ko4garM/CW_DEVOPS/internal/handlers"
	"github.com/ko4garM/CW_DEVOPS/internal/repository"
	"github.com/ko4garM/CW_DEVOPS/internal/services"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseDSN)
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Database migration error: %v", err)
	}

	experimentRepository := repository.NewExperimentRepository(db)
	experimentService := services.NewExperimentService(experimentRepository)
	experimentHandler := handlers.NewExperimentHandler(experimentService)

	resultService := services.NewResultService(experimentRepository)
	resultHandler := handlers.NewResultHandler(resultService)

	comparisonService := services.NewComparisonService(experimentRepository)
	comparisonHandler := handlers.NewComparisonHandler(comparisonService)

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://192.168.0.116:5173",
			"http://localhost:5173",
			"http://localhost:8080",
			"https://ko4garm.github.io",
		},
		AllowMethods: []string{
			"GET",
			"POST",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
		},
		AllowCredentials: false,
	}))

	router.Static("/docs", "./docs")

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "experiment-comparator",
		})
	})

	api := router.Group("/api/v1")
	{
		experiments := api.Group("/experiments")
		{
			experiments.POST("", experimentHandler.Create)
			experiments.GET("", experimentHandler.GetAll)
			experiments.GET("/:id", experimentHandler.GetByID)
			experiments.DELETE("/:id", experimentHandler.Delete)

			experiments.POST("/:id/results", resultHandler.Create)
			experiments.GET("/:id/results", resultHandler.GetAll)
			experiments.GET("/:id/compare", comparisonHandler.Compare)
		}
	}

	log.Printf("Server starting on port %s", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
