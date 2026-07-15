package scraper

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"web-scraper/internal/models"

	"golang.org/x/net/html"
)

// ScrapeURL scrapes a single URL and returns the result
func ScrapeURL(url string) models.ScrapeResult {
	startTime := time.Now()
	result := models.ScrapeResult{
		URL:       url,
		ScrapedAt: time.Now(),
	}

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	// Make request
	resp, err := client.Get(url)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.ContentType = resp.Header.Get("Content-Type")

	if resp.StatusCode != http.StatusOK {
		result.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return result
	}

	// Parse HTML
	doc, err := html.Parse(resp.Body)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to parse HTML: %v", err)
		return result
	}

	// Extract data
	result.Title = extractTitle(doc)
	result.Description = extractMetaDescription(doc)
	result.Headings = extractHeadings(doc)
	result.Links = extractLinks(doc, url)
	result.Images = extractImages(doc, url)
	result.WordCount = countWords(doc)

	result.ResponseTime = time.Since(startTime)

	return result
}

// extractTitle extracts the page title
func extractTitle(n *html.Node) string {
	var title string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "title" && n.FirstChild != nil {
			title = strings.TrimSpace(n.FirstChild.Data)
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)
	return title
}

// extractMetaDescription extracts the meta description
func extractMetaDescription(n *html.Node) string {
	var description string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "meta" {
			var name, content string
			for _, attr := range n.Attr {
				if attr.Key == "name" {
					name = attr.Val
				}
				if attr.Key == "content" {
					content = attr.Val
				}
			}
			if name == "description" {
				description = content
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)
	return description
}

// extractHeadings extracts h1, h2, h3, etc. headings
func extractHeadings(n *html.Node) map[string]string {
	headings := make(map[string]string)
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode {
			tag := n.Data
			if len(tag) == 2 && tag[0] == 'h' && tag[1] >= '1' && tag[1] <= '6' {
				text := extractText(n)
				if text != "" {
					if _, exists := headings[tag]; !exists {
						headings[tag] = text
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)
	return headings
}

// extractLinks extracts all links from the page
func extractLinks(n *html.Node, baseURL string) []string {
	var links []string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					href := strings.TrimSpace(attr.Val)
					if href != "" && !strings.HasPrefix(href, "#") && !strings.HasPrefix(href, "javascript:") {
						// Resolve relative URLs
						if strings.HasPrefix(href, "/") {
							// Relative to domain
							// Simple: just prepend base domain
							// In production, use url.Parse for proper resolution
						}
						links = append(links, href)
					}
					break
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)

	// Limit to first 50 links
	if len(links) > 50 {
		links = links[:50]
	}

	return links
}

// extractImages extracts all image URLs from the page
func extractImages(n *html.Node, baseURL string) []string {
	var images []string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "img" {
			for _, attr := range n.Attr {
				if attr.Key == "src" {
					src := strings.TrimSpace(attr.Val)
					if src != "" {
						images = append(images, src)
					}
					break
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)

	// Limit to first 20 images
	if len(images) > 20 {
		images = images[:20]
	}

	return images
}

// countWords counts the number of words in the page
func countWords(n *html.Node) int {
	text := extractText(n)
	words := strings.Fields(text)
	return len(words)
}

// extractText extracts all text from the node
func extractText(n *html.Node) string {
	var text string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.TextNode {
			text += n.Data + " "
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(n)
	return strings.TrimSpace(text)
}
