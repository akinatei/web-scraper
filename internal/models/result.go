package models

import "time"

type ScrapeResult struct {
	URL          string            `json:"url"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Headings     map[string]string `json:"headings"` // h1, h2, h3, etc.
	Links        []string          `json:"links"`
	Images       []string          `json:"images"`
	StatusCode   int               `json:"status_code"`
	ContentType  string            `json:"content_type"`
	ScrapedAt    time.Time         `json:"scraped_at"`
	ResponseTime time.Duration     `json:"response_time_ms"`
	WordCount    int               `json:"word_count"`
	Error        string            `json:"error,omitempty"`
}

type ScrapeRequest struct {
	URLs     []string `json:"urls" binding:"required"`
	MaxDepth int      `json:"max_depth"` // Not used in basic version
	MaxPages int      `json:"max_pages"` // Not used in basic version
}

type ScrapeResponse struct {
	Total   int               `json:"total"`
	Success int               `json:"success"`
	Failed  int               `json:"failed"`
	Results []ScrapeResult    `json:"results"`
	Errors  map[string]string `json:"errors,omitempty"`
}
