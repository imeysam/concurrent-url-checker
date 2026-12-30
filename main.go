package main

import (
	"fmt"
	"os"

	"github.com/imeysam/concurrent-url-checker/cmd/urlchecker"
)

func main() {

	if err := urlchecker.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}