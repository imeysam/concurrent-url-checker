package checker

import "time"

type Result struct {
	StatusCode   int
	ResponseTime time.Duration
	Success      bool
	Err          error
	URL          string
	Index        int
}
