package main

import (
	"log"
	"os"

	"pep_checker_app/internal/database"
	"pep_checker_app/internal/handlers"
	"pep_checker_app/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize database
	db, err := database.Initialize()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Setup router
	r := gin.Default()

	// CORS middleware
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000", "http://localhost:5173"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowCredentials = true
	r.Use(cors.New(config))

	// Request logging middleware
	r.Use(middleware.RequestLogger())

	// Initialize handlers
	h := handlers.NewHandler(db)

	// API routes
	api := r.Group("/api/v1")
	{
		// PEP Person routes
		api.GET("/peps", h.GetPEPs)
		api.GET("/peps/:id", h.GetPEP)
		api.POST("/peps", h.CreatePEP)
		api.PUT("/peps/:id", h.UpdatePEP)
		api.DELETE("/peps/:id", h.DeletePEP)
		api.GET("/peps/:id/relationships", h.GetPEPRelationships)
		api.POST("/peps/:id/edd-review", h.ScheduleEDDReview)
		api.POST("/peps/:id/approval", h.RequestApproval)
		api.POST("/peps/:id/verify-xacxom", h.VerifyWithXacxom)

		// PEP Relationship routes
		api.GET("/relationships", h.GetRelationships)
		api.GET("/relationships/:id", h.GetRelationship)
		api.POST("/relationships", h.CreateRelationship)
		api.PUT("/relationships/:id", h.UpdateRelationship)
		api.DELETE("/relationships/:id", h.DeleteRelationship)

		// PEP Screening routes
		api.GET("/screenings", h.GetScreenings)
		api.GET("/screenings/:id", h.GetScreening)
		api.POST("/screenings", h.CreateScreening)
		api.POST("/screenings/:id/screen", h.ScreenName)

		// AI Search routes
		api.POST("/ai/search-peps", h.AISearchPEPs)
		api.POST("/ai/search-positions", h.AISearchPositions)

		// Position Template routes
		api.GET("/position-templates", h.GetPositionTemplates)
		api.GET("/position-templates/:id", h.GetPositionTemplate)
		api.POST("/position-templates", h.CreatePositionTemplate)
		api.PUT("/position-templates/:id", h.UpdatePositionTemplate)
		api.DELETE("/position-templates/:id", h.DeletePositionTemplate)

		// Web Scraper routes
		api.POST("/scraper/start", h.StartScraping)
		api.GET("/scraper/results", h.GetScrapingResults)

		// Countries route
		api.GET("/countries", h.GetCountries)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

