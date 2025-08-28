# Web Scraper

A simple and efficient Go-based web scraping application that can extract data from websites.

## Features

- Extract basic page information (title, description, headers, links)
- Custom CSS selector support for targeted scraping
- Multiple output formats (default human-readable, JSON)
- Built-in HTTP client with timeout handling
- CLI interface with flags and options

## Installation

1. Clone the repository:

```bash
git clone <repository-url>
cd booking-com-vacancy-informer
```

2. Install dependencies:

```bash
go mod tidy
```

3. Build the application:

```bash
go build -o scraper .
```

## Usage

### Basic Usage

Scrape a website and get all basic information:

```bash
./scraper scrape https://example.com
```

### Output in JSON format

```bash
./scraper scrape https://example.com --format json
```

### Use CSS selectors to extract specific elements

```bash
./scraper scrape https://example.com --selector "h1, h2"
./scraper scrape https://example.com -s ".product-title"
```

### Examples

1. Extract all headings from a page:

```bash
./scraper scrape https://news.ycombinator.com --selector "a.storylink"
```

2. Get page data in JSON format:

```bash
./scraper scrape https://example.com --format json
```

3. Extract specific product information:

```bash
./scraper scrape https://example-store.com --selector ".price, .product-name"
```

## API

The scraper provides a simple Go API that you can use in your own applications:

```go
package main

import (
    "fmt"
    "log"
)

func main() {
    // Create a new scraper
    scraper := NewScraper()

    // Scrape a website
    data, err := scraper.Scrape("https://example.com")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Title: %s\n", data.Title)
    fmt.Printf("Description: %s\n", data.Description)

    // Use custom selectors
    results, err := scraper.ScrapeWithSelector("https://example.com", "h1")
    if err != nil {
        log.Fatal(err)
    }

    for _, result := range results {
        fmt.Println(result)
    }
}
```

## Data Structure

The scraper returns data in the following structure:

```go
type ScrapedData struct {
    URL         string            `json:"url"`
    Title       string            `json:"title"`
    Description string            `json:"description"`
    Links       []string          `json:"links"`
    Headers     map[string]string `json:"headers"`
    Timestamp   time.Time         `json:"timestamp"`
}
```

## Dependencies

- [goquery](https://github.com/PuerkitoBio/goquery) - jQuery-like server-side HTML manipulation
- [cobra](https://github.com/spf13/cobra) - CLI library for Go

## License

This project is open source and available under the [MIT License](LICENSE).
