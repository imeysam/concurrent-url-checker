package checker

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type Job struct {
	URL   string
	Index int
}

// Check a URL
func check(url string, client *http.Client, index int) Result {
	start := time.Now()

	resp, err := client.Get(url)

	if err != nil {
		return Result{
			URL:          url,
			ResponseTime: time.Since(start),
			Success:      false,
			Err:          err,
			Index:        index,
		}
	}

	defer resp.Body.Close()

	_, err = io.Copy(io.Discard, resp.Body)

	elapsed := time.Since(start)

	if err != nil {
		return Result{
			URL:          url,
			StatusCode:   resp.StatusCode,
			ResponseTime: elapsed,
			Success:      false,
			Err:          err,
			Index:        index,
		}
	}

	return Result{
		URL:          url,
		StatusCode:   resp.StatusCode,
		ResponseTime: elapsed,
		Success:      resp.StatusCode >= 200 && resp.StatusCode < 400,
		Index:        index,
	}
}

// Runing Worker pool then check URLs
func CheckURLs(
	urls []string,
	numWorkers int,
	timeout time.Duration,
) ([]Result, error) {

	if len(urls) == 0 {
		return nil, fmt.Errorf("no URLs provided")
	}

	if numWorkers <= 0 {
		return nil, fmt.Errorf("workers must be greater than zero")
	}

	if timeout <= 0 {
		return nil, fmt.Errorf("timeout must be greater than zero")
	}

	if numWorkers > len(urls) {
		numWorkers = len(urls)
	}

	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	defer client.CloseIdleConnections()

	jobs := make(chan Job, len(urls))
	results := make(chan Result, len(urls))

	var wg sync.WaitGroup

	// Generate workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for job := range jobs {
				result := check(job.URL, client, job.Index)
				results <- result
			}
		}()
	}

	// Sending Jobs
	for i, url := range urls {
		jobs <- Job{
			URL:   url,
			Index: i,
		}
	}

	close(jobs)

	// finish workers waiting
	wg.Wait()

	close(results)

	// Collecting and sorting results
	allResults := make([]Result, len(urls))

	for result := range results {
		allResults[result.Index] = result
	}

	return allResults, nil
}
