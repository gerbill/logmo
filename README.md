# Logmo

A simple logging package for Go applications.

## Installation

```bash
go get github.com/gerbill/logmo
```

## Quick Start

```go
package main

import (
	"errors"

	"github.com/gerbill/logmo"
)

func main() {
	// Create a new logger with default settings
	logger := logmo.New(logmo.LogmoOpts{
        LogDirPath: "_logs",
        Name: "myapp",
    })

	// Log messages at different levels
	logger.Info("Application started")
	logger.Debug("Debug information: %s", "some debug data")
	logger.Warn("Warning: resource usage is high")
	logger.Error("Error occurred: %v", errors.New("some error"))

	// Log JSON data
	data := map[string]interface{}{
		"user_id": 123,
		"action":  "login",
		"ip":      "192.168.1.1",
	}
	logger.Json(data)
}
```
Outputs to console:
```
2025Nov17|16:20:19.181+03| myapp ⓘ[INFO] Application started
2025Nov17|16:20:19.181+03| myapp ⚠️[WARN] Warning: resource usage is high
2025Nov17|16:20:19.181+03| myapp ❌[ERROR] Error occurred: some error
```

And outputs to `_logs/17.log` file:
```log
2025Nov17|16:20:19.181+03| | myapp [ⓘ INFO] Application started
2025Nov17|16:20:19.181+03| | myapp [DEBUG] Debug information: some debug data
2025Nov17|16:20:19.181+03| | myapp [⚠️ WARN] Warning: resource usage is high
2025Nov17|16:20:19.181+03| | myapp [❌ ERROR] Error occurred: some error
2025Nov17|16:20:19.182+03| | myapp [DEBUG] map[string]interface {}: {
   "action": "login",
   "ip": "192.168.1.1",
   "user_id": 123
 }
 ```

## Configuration

```go
// Custom configuration
logger := logmo.New(logmo.LogmoOpts{
    LogDirPath: "/var/log/myapp",  // Custom log directory
    Prefix:     "myapp",           // Custom prefix for log messages
})

// Default configuration (uses "_logs" directory and "logmo" prefix)
logger := logmo.New(logmo.LogmoOpts{})
```

## Log Levels

- **Debug**: Logs to file only (no console output)
- **Info**: Logs to both file and console
- **Warn**: Logs to both file and console
- **Error**: Logs to both file and console
- **Fatal**: Logs to both file and console, then panics
- **Print**: Console output only (no file logging)
- **Json**: Logs structured data as JSON (uses Debug level)

## Log File Format

Log files are named by day (e.g., `18.log` for the 18th day of the month) and contain entries in the following format:

```
2025Aug_18|15:04:05.000+03| | logmo [ⓘ INFO] Application started
2025Aug_18|15:04:05.001+03| | logmo [DEBUG] Debug information: some debug data
2025Aug_18|15:04:05.002+03| | logmo [⚠️ WARN] Warning: resource usage is high
```

## Testing

The package includes a comprehensive test suite with 91.8% code coverage.

### Running Tests

```bash
# Run all tests
go test

# Run tests with verbose output
go test -v

# Run tests with coverage
go test -cover

# Run benchmarks
go test -bench=.

# Run tests and benchmarks
go test -v -bench=.
```

### Test Structure

- **Unit Tests**: Test individual functions and methods
- **Integration Tests**: Test the complete logging workflow
- **Benchmark Tests**: Performance testing for critical functions
- **Test Helpers**: Utility functions for common test operations

### Test Files

- `logmo_test.go`: Main test suite
- `test_helpers.go`: Test utility functions

## API Reference

### Types

```go
type Logmo struct {
    opts LogmoOpts
}

type LogmoOpts struct {
    LogDirPath string // Directory for log files
    Prefix     string // Prefix for log messages
}
```

### Functions

```go
// Create a new logger instance
func New(opts LogmoOpts) *Logmo

// Log methods
func (l *Logmo) Debug(format string, v ...any)
func (l *Logmo) Info(format string, v ...any)
func (l *Logmo) Warn(format string, v ...any)
func (l *Logmo) Error(format string, v ...any)
func (l *Logmo) Fatal(format string, v ...any)
func (l *Logmo) Print(format string, v ...any)
func (l *Logmo) Json(jsonDataObject any)
```

### Constants

```go
const (
    DefaultLogDirPath = "_logs"  // Default log directory
    DefaultPrefix     = "logmo"  // Default log prefix
)
```

## Examples

### Basic Logging

```go
logger := logmo.New(logmo.LogmoOpts{})
logger.Info("Server started on port %d", 8080)
logger.Debug("Configuration loaded: %+v", config)
```

### Save indented JSON to log file

```go
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

user := User{ID: 1, Name: "John Doe"}
logger.Json(user)
```

### Error Logging

```go
if err != nil {
    logger.Error("Failed to process request: %v", err)
    return err
}
```

### Custom Configuration

```go
logger := logmo.New(logmo.LogmoOpts{
    LogDirPath: "/var/log/myapp",
    Prefix:     "myapp",
})
logger.Info("Custom logger initialized")
```


### Sending logs to Telegram via https://urgent.oxton.ru/
Please read the Quick Start guide at https://urgent.oxton.ru/ to get your API key and get basic understanding of this service. There you will have to register with their Telegram bot https://t.me/urgent_notifier_bot and (optionally) create a group for your logs.
```go
logger := logmo.New(logmo.LogmoOpts{
    LogDirPath: "/var/log/myapp",
    Prefix:     "myapp",
    HTTP: logmo.HTTPOpts{
        URL: "https://urgent.oxton.ru/api/notification",
        APIKey: "your_api_key",
    },
})
logger.Send("Hello, world!")
```