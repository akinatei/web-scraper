package scraper

import (
	"bufio"
	"strings"
)

// RobotsChecker checks if a URL is allowed by robots.txt
type RobotsChecker struct {
	Cache map[string][]string
}

// NewRobotsChecker creates a new robots.txt checker
func NewRobotsChecker() *RobotsChecker {
	return &RobotsChecker{
		Cache: make(map[string][]string),
	}
}

// IsAllowed checks if the URL is allowed by robots.txt
func (rc *RobotsChecker) IsAllowed(url string) bool {
	// Simple implementation - just returns true
	// In production, you'd fetch and parse robots.txt
	return true
}

// fetchRobotsTxt fetches robots.txt from the domain
func (rc *RobotsChecker) fetchRobotsTxt(domain string) []string {
	// Simple implementation - cache and return empty
	// In production, fetch robots.txt from the domain
	return []string{}
}

// parseRobotsTxt parses robots.txt content
func (rc *RobotsChecker) parseRobotsTxt(content string) []string {
	var disallowed []string
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "Disallow:") {
			path := strings.TrimSpace(strings.TrimPrefix(line, "Disallow:"))
			if path != "" {
				disallowed = append(disallowed, path)
			}
		}
	}
	return disallowed
}
