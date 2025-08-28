package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// ScrapedData represents the structure of data we extract from websites
type ScrapedData struct {
	URL         string            `json:"url"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Links       []string          `json:"links"`
	Headers     map[string]string `json:"headers"`
	Timestamp   time.Time         `json:"timestamp"`
}

// HTTPClient interface for making HTTP requests
type HTTPClient interface {
	Get(url string) (*http.Response, error)
}

// Scraper handles web scraping operations
type Scraper struct {
	client  HTTPClient
	timeout time.Duration
}

// NewScraper creates a new scraper instance
func NewScraper() *Scraper {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	return &Scraper{
		client:  client,
		timeout: 30 * time.Second,
	}
}

// ScrapeWebsite scrapes a website and returns structured data
func ScrapeWebsite(url string) (*ScrapedData, error) {
	scraper := NewScraper()
	return scraper.Scrape(url)
}

// Scrape performs the actual scraping operation
func (s *Scraper) Scrape(url string) (*ScrapedData, error) {
	// Validate URL
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	// Make HTTP request
	resp, err := s.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-200 status code: %d", resp.StatusCode)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Extract data
	data := &ScrapedData{
		URL:       url,
		Timestamp: time.Now(),
		Headers:   make(map[string]string),
		Links:     make([]string, 0),
	}

	// Extract title
	data.Title = doc.Find("title").First().Text()
	data.Title = strings.TrimSpace(data.Title)

	// Extract meta description
	metaDesc := doc.Find("meta[name='description']").First()
	if metaDesc.Length() > 0 {
		content, exists := metaDesc.Attr("content")
		if exists {
			data.Description = strings.TrimSpace(content)
		}
	}

	// Extract headers (h1-h6)
	headerSelectors := []string{"h1", "h2", "h3", "h4", "h5", "h6"}
	for _, selector := range headerSelectors {
		doc.Find(selector).Each(func(i int, s *goquery.Selection) {
			text := strings.TrimSpace(s.Text())
			if text != "" {
				key := fmt.Sprintf("%s_%d", selector, i+1)
				data.Headers[key] = text
			}
		})
	}

	// Extract links
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists && href != "" {
			// Convert relative URLs to absolute
			if strings.HasPrefix(href, "/") {
				href = url + href
			} else if !strings.HasPrefix(href, "http") && !strings.HasPrefix(href, "mailto:") {
				href = url + "/" + href
			}
			data.Links = append(data.Links, href)
		}
	})

	return data, nil
}

// ScrapeWithSelector scrapes specific elements using CSS selectors
func (s *Scraper) ScrapeWithSelector(url, selector string) ([]string, error) {
	// Validate URL
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	// Make HTTP request
	resp, err := s.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-200 status code: %d", resp.StatusCode)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Extract elements using the provided selector
	var results []string
	doc.Find(selector).Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" {
			results = append(results, text)
		}
	})

	return results, nil
}
