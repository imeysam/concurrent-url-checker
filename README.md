# Concurrent URL Checker

A lightweight concurrent command-line tool written in Go for checking the availability and HTTP status of multiple URLs.

## Features

- Concurrent HTTP requests using Goroutines.
- Worker Pool pattern for controlling concurrency.
- Configurable number of workers.
- Configurable HTTP request timeout.
- URL input through command-line arguments or a file.
- HTTP status code detection.
- Response time measurement.
- Ordered results matching the original input.
- Summary report with successful and failed checks.
- Command-line help and usage instructions.
- Built using Go Standard Library.

## Requirements

- Go 1.23 or later

## Installation

Clone the repository:

```bash
git clone https://github.com/imeysam/concurrent-url-checker.git
```

Navigate to the project directory:

```bash
cd concurrent-url-checker
```

Download dependencies:

```bash
go mod download
```

## Usage

### Check URLs directly

```bash
go run . https://google.com https://github.com
```

### Specify the number of workers

```bash
go run . --workers 5 https://google.com https://github.com
```

### Read URLs from a file

```bash
go run . --file urls.txt
```

### Specify a custom timeout

```bash
go run . --timeout 10s https://google.com
```

### Combine options

```bash
go run . --file urls.txt --workers 20 --timeout 5s
```

### Display help

```bash
go run . --help
```

Or:

```bash
go run . -h
```

## CLI Arguments

| Argument | Default | Description |
|---|---|---|
| `--file` | Empty | Path to a file containing URLs |
| `--workers` | `10` | Maximum number of concurrent workers |
| `--timeout` | `5s` | HTTP request timeout |
| `-h`, `--help` | - | Display usage instructions |

## Input File Format

Each URL must be placed on a separate line.

Example `urls.txt`:

```text
https://google.com
https://github.com
https://golang.org

# This is a comment
https://stackoverflow.com
```

Empty lines and lines starting with `#` are ignored.

## Output Example

```text
==================================================
             CONCURRENT URL CHECKER
==================================================

URL                            STATUS     HTTP       TIME
-----------------------------------------------------------------
https://google.com             UP         200        120ms
https://github.com             UP         200        245ms
https://example.com            DOWN       404        180ms

-----------------------------------------------------------------
Total URLs:       3
Successful:       2
Failed:           1
Total Duration:   250ms
-----------------------------------------------------------------
```

## Project Structure

```text
concurrent-url-checker/
├── cmd/
│   └── urlchecker/
│       └── root.go
├── internal/
│   ├── checker/
│   │   ├── checker.go
│   │   └── result.go
│   └── reporter/
│       └── reporter.go
├── main.go
├── go.mod
├── README.md
└── .gitignore
```

## Concurrency Architecture

The application uses the Worker Pool pattern:

1. URLs are converted into jobs.
2. Jobs are sent through a buffered channel.
3. A configurable number of Goroutines consume jobs.
4. Each worker performs an HTTP request.
5. Results are sent through a results channel.
6. The main checker waits for all workers to finish.
7. Results are collected and ordered according to the original input.

## Testing

Run all tests:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

Run static analysis:

```bash
go vet ./...
```

## Build

Build the executable:

```bash
go build -o urlchecker .
```

Run the executable:

```bash
./urlchecker --help
```

## License

MIT License