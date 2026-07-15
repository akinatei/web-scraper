package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"web-scraper/internal/models"
	"web-scraper/internal/scraper"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// ScrapeHandler handles the scrape request
func ScrapeHandler(c *gin.Context) {
	var req models.ScrapeRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if len(req.URLs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "At least one URL is required"})
		return
	}

	// Validate URLs
	var validURLs []string
	for _, url := range req.URLs {
		if url != "" {
			validURLs = append(validURLs, url)
		}
	}

	if len(validURLs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No valid URLs provided"})
		return
	}

	// Get configuration from env
	maxWorkers := 10 // Default
	rateLimit := 500 * time.Millisecond

	if workers := os.Getenv("MAX_WORKERS"); workers != "" {
		if w, err := fmt.Sscanf(workers, "%d", &maxWorkers); err == nil && w == 1 {
			// Use the value
		}
	}

	// Create worker pool
	wp := scraper.NewWorkerPool(maxWorkers, rateLimit)

	// Scrape concurrently
	results := wp.ScrapeConcurrent(validURLs)

	// Prepare response
	response := models.ScrapeResponse{
		Total:   len(validURLs),
		Results: results,
		Errors:  make(map[string]string),
	}

	// Count successes and failures
	for _, result := range results {
		if result.Error != "" {
			response.Failed++
			response.Errors[result.URL] = result.Error
		} else {
			response.Success++
		}
	}

	// Save results to file
	if err := saveResults(results); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Failed to save results: %v\n", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Scraping completed",
		"response": response,
	})
}

// GetResultsHandler returns previously saved results
func GetResultsHandler(c *gin.Context) {
	// Load results from the latest file
	files, err := filepath.Glob("results/scrape_*.json")
	if err != nil || len(files) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"data": []models.ScrapeResult{},
		})
		return
	}

	// Get the most recent file
	latest := files[len(files)-1]
	data, err := os.ReadFile(latest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read results"})
		return
	}

	var results []models.ScrapeResult
	if err := json.Unmarshal(data, &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse results"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": results,
		"file": filepath.Base(latest),
	})
}

// RenderIndexPage renders the main page
func RenderIndexPage(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "Web Scraper",
	})
}

// RenderResultsPage renders the results page
func RenderResultsPage(c *gin.Context) {
	// Load results from the latest file
	files, err := filepath.Glob("results/scrape_*.json")
	if err != nil || len(files) == 0 {
		c.HTML(http.StatusOK, "results.html", gin.H{
			"title":   "Scraping Results",
			"results": []models.ScrapeResult{},
		})
		return
	}

	// Get the most recent file
	latest := files[len(files)-1]
	data, err := os.ReadFile(latest)
	if err != nil {
		c.HTML(http.StatusOK, "results.html", gin.H{
			"title":   "Scraping Results",
			"results": []models.ScrapeResult{},
			"error":   "Failed to read results",
		})
		return
	}

	var results []models.ScrapeResult
	if err := json.Unmarshal(data, &results); err != nil {
		c.HTML(http.StatusOK, "results.html", gin.H{
			"title":   "Scraping Results",
			"results": []models.ScrapeResult{},
			"error":   "Failed to parse results",
		})
		return
	}

	c.HTML(http.StatusOK, "results.html", gin.H{
		"title":   "Scraping Results",
		"results": results,
		"file":    filepath.Base(latest),
		"total":   len(results),
	})
}

// saveResults saves results to a JSON file
func saveResults(results []models.ScrapeResult) error {
	// Ensure results directory exists
	if err := os.MkdirAll("results", 0755); err != nil {
		return err
	}

	// Create filename with timestamp
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := filepath.Join("results", fmt.Sprintf("scrape_%s.json", timestamp))

	// Marshal results to JSON
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}

	// Write to file
	return os.WriteFile(filename, data, 0644)
}

// Load environment variables (called from main)
func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		// .env file not found, use defaults
	}
}
