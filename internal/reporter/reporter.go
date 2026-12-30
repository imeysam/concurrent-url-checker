package reporter

import (
	"fmt"
	"strings"
	"time"

	"github.com/imeysam/concurrent-url-checker/internal/checker"
)

const (
	urlWidth    = 30
	statusWidth = 10
)

// Show Results
func PrintResults(results []checker.Result, totalDuration time.Duration) {

	successCount := 0
	failCount := 0

	for _, result := range results {
		if result.Success {
			successCount++
		} else {
			failCount++
		}
	}

	separator := strings.Repeat("=", 50)
	lineSep := strings.Repeat("-", 65)

	fmt.Println(separator)
	fmt.Println("             CONCURRENT URL CHECKER")
	fmt.Println(separator)
	fmt.Println()

	// Table header
	fmt.Printf(
		"%-*s %-*s %-10s %s\n",
		urlWidth,
		"URL",
		statusWidth,
		"STATUS",
		"HTTP",
		"TIME",
	)

	fmt.Println(lineSep)

	// show results
	for _, result := range results {

		urlDisplay := truncate(result.URL, urlWidth)

		status := "DOWN"
		httpStatus := "-"

		if result.StatusCode != 0 {
			httpStatus = fmt.Sprintf("%d", result.StatusCode)
		}

		if result.Success {
			status = "UP"
		}

		fmt.Printf(
			"%-*s %-*s %-10s %s\n",
			urlWidth,
			urlDisplay,
			statusWidth,
			status,
			httpStatus,
			formatDuration(result.ResponseTime),
		)
	}

	// final stats
	fmt.Println()
	fmt.Println(lineSep)

	fmt.Printf("Total URLs:       %d\n", len(results))
	fmt.Printf("Successful:       %d\n", successCount)
	fmt.Printf("Failed:           %d\n", failCount)
	fmt.Printf("Total Duration:   %s\n", formatDuration(totalDuration))

	fmt.Println(lineSep)
}

// make shorter long URLs
func truncate(s string, max int) string {

	runes := []rune(s)

	if len(runes) <= max {
		return s
	}

	if max <= 3 {
		return string(runes[:max])
	}

	return string(runes[:max-3]) + "..."
}

// Format the time
func formatDuration(d time.Duration) string {

	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}

	return fmt.Sprintf("%.2fs", d.Seconds())
}
