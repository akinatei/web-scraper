package main

import (
	"log"
	"os"

	"web-scraper/internal/handlers"
	"web-scraper/internal/templates"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables
	handlers.LoadEnv()

	// Create Gin router
	router := gin.Default()

	// Load HTML templates
	router.HTMLRender = templates.LoadTemplates()

	// Serve static files
	router.Static("/static", "./static")

	// Create results directory if it doesn't exist
	if err := os.MkdirAll("results", 0755); err != nil {
		log.Printf("Warning: Failed to create results directory: %v", err)
	}

	// HTML routes
	router.GET("/", handlers.RenderIndexPage)
	router.GET("/results", handlers.RenderResultsPage)

	// API routes
	api := router.Group("/api")
	{
		api.POST("/scrape", handlers.ScrapeHandler)
		api.GET("/results", handlers.GetResultsHandler)
	}

	// Start server
	log.Println("🕷️ Web Scraper starting on http://localhost:8080")
	log.Println("📊 Results will be saved to ./results/ directory")
	router.Run(":8080")
}
