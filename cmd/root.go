package cmd

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/imeysam/concurrent-url-checker/internal/checker"
	"github.com/imeysam/concurrent-url-checker/internal/reporter"
)

// Execute the application
func Execute() error {

	fs := flag.NewFlagSet("urlchecker", flag.ContinueOnError)

	fs.SetOutput(os.Stderr)

	var (
		filePath string
		workers  int
		timeout  time.Duration
		help     bool
	)

	fs.StringVar(
		&filePath,
		"file",
		"",
		"Path to the file containing URLs",
	)

	fs.IntVar(
		&workers,
		"workers",
		10,
		"Number of concurrent workers",
	)

	fs.DurationVar(
		&timeout,
		"timeout",
		5*time.Second,
		"HTTP request timeout (example: 5s, 10s)",
	)

	fs.BoolVar(
		&help,
		"help",
		false,
		"Display help information",
	)

	fs.BoolVar(
		&help,
		"h",
		false,
		"Display help information",
	)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, `
Concurrent URL Checker

A concurrent CLI tool for checking URL availability and HTTP status.

USAGE:

  urlchecker [OPTIONS] [URL...]

OPTIONS:

  --file string
        Path to a file containing URLs.

  --workers int
        Number of concurrent workers.
        Default: 10

  --timeout duration
        HTTP request timeout.
        Default: 5s

  -h, --help
        Display this help message.

EXAMPLES:

  urlchecker https://google.com https://github.com

  urlchecker --workers 5 https://google.com https://github.com

  urlchecker --file urls.txt

  urlchecker --file urls.txt --workers 20 --timeout 10s

  urlchecker --help

`)
	}

	// Process args
	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return err
	}

	if help {
		fs.Usage()
		return nil
	}

	// Settings validation
	if workers <= 0 {
		return fmt.Errorf("workers must be greater than zero")
	}

	if timeout <= 0 {
		return fmt.Errorf("timeout must be greater than zero")
	}

	var urls []string

	// Fetch URLs from args
	positionalParams := fs.Args()

	if len(positionalParams) > 0 {
		urls = positionalParams
	} else if filePath != "" {
		// Fetch URLs from file
		fileURLs, err := readURLsFromFile(filePath)

		if err != nil {
			return err
		}

		urls = fileURLs
	} else {
		return fmt.Errorf("provide URLs as arguments or use --file")
	}

	if len(urls) == 0 {
		return fmt.Errorf("no URLs found")
	}

	// URLs validation
	for _, rawURL := range urls {
		if err := validateURL(rawURL); err != nil {
			return fmt.Errorf("invalid URL %q: %w", rawURL, err)
		}
	}

	// Run checker
	start := time.Now()

	results, err := checker.CheckURLs(urls, workers, timeout)

	if err != nil {
		return err
	}

	totalDuration := time.Since(start)

	// Show Results
	reporter.PrintResults(results, totalDuration)

	return nil
}

// Fetch URLs from file
func readURLsFromFile(path string) ([]string, error) {

	file, err := os.Open(path)

	if err != nil {
		return nil, fmt.Errorf("opening file: %w", err)
	}

	defer file.Close()

	var urls []string

	scanner := bufio.NewScanner(file)

	// Increase the maximum size of each line
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {

		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		// Ignoring comments
		if strings.HasPrefix(line, "#") {
			continue
		}

		urls = append(urls, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading URL file: %w", err)
	}

	return urls, nil
}

// URL Validation
func validateURL(rawURL string) error {

	parsedURL, err := url.ParseRequestURI(rawURL)

	if err != nil {
		return fmt.Errorf("invalid URL format")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("only HTTP and HTTPS URLs are supported")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("URL host is required")
	}

	return nil
}
