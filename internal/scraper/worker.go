package scraper

import (
	"sync"
	"time"

	"web-scraper/internal/models"
)

type WorkerPool struct {
	MaxWorkers int
	RateLimit  time.Duration // Time between requests per worker
}

type ScrapeJob struct {
	URL    string
	Result chan models.ScrapeResult
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(maxWorkers int, rateLimit time.Duration) *WorkerPool {
	return &WorkerPool{
		MaxWorkers: maxWorkers,
		RateLimit:  rateLimit,
	}
}

// ScrapeConcurrent scrapes multiple URLs concurrently
func (wp *WorkerPool) ScrapeConcurrent(urls []string) []models.ScrapeResult {
	if len(urls) == 0 {
		return []models.ScrapeResult{}
	}

	// Create job channel and results channel
	jobs := make(chan ScrapeJob, len(urls))
	results := make(chan models.ScrapeResult, len(urls))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < wp.MaxWorkers; i++ {
		wg.Add(1)
		go wp.worker(jobs, results, &wg)
	}

	// Send jobs
	for _, url := range urls {
		jobs <- ScrapeJob{
			URL:    url,
			Result: results,
		}
	}
	close(jobs)

	// Wait for all workers to finish
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var scrapeResults []models.ScrapeResult
	for result := range results {
		scrapeResults = append(scrapeResults, result)
	}

	return scrapeResults
}

// worker processes jobs from the job channel
func (wp *WorkerPool) worker(jobs <-chan ScrapeJob, results chan<- models.ScrapeResult, wg *sync.WaitGroup) {
	defer wg.Done()

	// Rate limiting ticker
	ticker := time.NewTicker(wp.RateLimit)
	defer ticker.Stop()

	for job := range jobs {
		<-ticker.C // Wait for rate limit

		// Scrape the URL
		result := ScrapeURL(job.URL)

		// Send result back
		results <- result
	}
}
