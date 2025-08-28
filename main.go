package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "scraper",
	Short: "A simple web scraper application",
	Long:  `A CLI application for scraping websites and extracting data.`,
}

var (
	outputFormat string
	selector     string
)

var scrapeCmd = &cobra.Command{
	Use:   "scrape [url]",
	Short: "Scrape a website for data",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		url := args[0]
		fmt.Printf("Scraping URL: %s\n", url)

		scraper := NewScraper()

		// If selector is provided, use selector-based scraping
		if selector != "" {
			results, err := scraper.ScrapeWithSelector(url, selector)
			if err != nil {
				log.Fatalf("Error scraping with selector: %v", err)
			}

			fmt.Printf("Found %d elements:\n", len(results))
			for i, result := range results {
				fmt.Printf("%d: %s\n", i+1, result)
			}
			return
		}

		// Default full page scraping
		data, err := scraper.Scrape(url)
		if err != nil {
			log.Fatalf("Error scraping website: %v", err)
		}

		// Output based on format
		switch outputFormat {
		case "json":
			printJSON(data)
		default:
			printDefault(data)
		}
	},
}

func init() {
	scrapeCmd.Flags().StringVarP(&outputFormat, "format", "f", "default", "Output format (default, json)")
	scrapeCmd.Flags().StringVarP(&selector, "selector", "s", "", "CSS selector to extract specific elements")
	rootCmd.AddCommand(scrapeCmd)
}

func printJSON(data *ScrapedData) {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Fatalf("Error marshaling to JSON: %v", err)
	}
	fmt.Println(string(jsonData))
}

func printDefault(data *ScrapedData) {
	fmt.Printf("\n=== Scraping Results ===\n")
	fmt.Printf("URL: %s\n", data.URL)
	fmt.Printf("Title: %s\n", data.Title)
	fmt.Printf("Description: %s\n", data.Description)
	fmt.Printf("Scraped at: %s\n\n", data.Timestamp.Format("2006-01-02 15:04:05"))

	if len(data.Headers) > 0 {
		fmt.Printf("Headers found:\n")
		for key, value := range data.Headers {
			fmt.Printf("  %s: %s\n", key, value)
		}
		fmt.Println()
	}

	if len(data.Links) > 0 {
		fmt.Printf("Links found (%d total):\n", len(data.Links))
		for i, link := range data.Links {
			if i < 10 { // Show first 10 links
				fmt.Printf("  %s\n", link)
			}
		}
		if len(data.Links) > 10 {
			fmt.Printf("  ... and %d more links\n", len(data.Links)-10)
		}
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
