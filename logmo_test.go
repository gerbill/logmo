package logmo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name     string
		opts     LogmoOpts
		expected LogmoOpts
	}{
		{
			name: "with custom options",
			opts: LogmoOpts{
				LogDirPath: "/tmp/test_logs",
				Name:       "test_prefix",
			},
			expected: LogmoOpts{
				LogDirPath: "/tmp/test_logs",
				Name:       "test_prefix",
			},
		},
		{
			name: "with empty options",
			opts: LogmoOpts{},
			expected: LogmoOpts{
				LogDirPath: DefaultLogDirPath,
				Name:       DefaultName,
			},
		},
		{
			name: "with only log dir path",
			opts: LogmoOpts{
				LogDirPath: "/tmp/custom_logs",
			},
			expected: LogmoOpts{
				LogDirPath: "/tmp/custom_logs",
				Name:       DefaultName,
			},
		},
		{
			name: "with only prefix",
			opts: LogmoOpts{
				Name: "custom_prefix",
			},
			expected: LogmoOpts{
				LogDirPath: DefaultLogDirPath,
				Name:       "custom_prefix",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clean up any existing test directories
			if tt.opts.LogDirPath != "" && tt.opts.LogDirPath != DefaultLogDirPath {
				defer os.RemoveAll(tt.opts.LogDirPath)
			}

			logmo := New(tt.opts)

			if logmo.opts.LogDirPath != tt.expected.LogDirPath {
				t.Errorf("expected LogDirPath %s, got %s", tt.expected.LogDirPath, logmo.opts.LogDirPath)
			}

			if logmo.opts.Name != tt.expected.Name {
				t.Errorf("expected Name %s, got %s", tt.expected.Name, logmo.opts.Name)
			}

			// Check if directory was created
			if _, err := os.Stat(logmo.opts.LogDirPath); os.IsNotExist(err) {
				t.Errorf("expected log directory to be created at %s", logmo.opts.LogDirPath)
			}
		})
	}
}

func TestGetLogFilePath(t *testing.T) {
	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: "/tmp/test_logs",
			Name:       "test",
		},
	}

	expectedDay := time.Now().Format("02")
	expectedPath := filepath.Join("/tmp/test_logs", expectedDay+".log")

	actualPath := logmo.getLogFilePath()
	if actualPath != expectedPath {
		t.Errorf("expected path %s, got %s", expectedPath, actualPath)
	}
}

func TestGetNextDayLogFilePath(t *testing.T) {
	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: "/tmp/test_logs",
			Name:       "test",
		},
	}

	expectedNextDay := time.Now().AddDate(0, 0, 1).Format("02")
	expectedPath := filepath.Join("/tmp/test_logs", expectedNextDay+".log")

	actualPath := logmo.getNextDayLogFilePath()
	if actualPath != expectedPath {
		t.Errorf("expected path %s, got %s", expectedPath, actualPath)
	}
}

func TestWriteLog(t *testing.T) {
	testDir := "/tmp/test_write_log"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "test",
		},
	}

	// Test writing a log message
	logmo.writeLog("TEST", "test message")

	// Check if log file was created
	logFilePath := logmo.getLogFilePath()
	if _, err := os.Stat(logFilePath); os.IsNotExist(err) {
		t.Fatalf("log file was not created at %s", logFilePath)
	}

	// Read the log file and verify content
	content, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "test") {
		t.Errorf("log content does not contain expected prefix: %s", contentStr)
	}
	if !strings.Contains(contentStr, "TEST") {
		t.Errorf("log content does not contain expected level: %s", contentStr)
	}
	if !strings.Contains(contentStr, "test message") {
		t.Errorf("log content does not contain expected message: %s", contentStr)
	}
}

func TestDebug(t *testing.T) {
	testDir := "/tmp/test_debug"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "test",
		},
	}

	// Test debug logging
	logmo.Debug("debug message %d", 123)

	// Check if log file was created and contains debug message
	logFilePath := logmo.getLogFilePath()
	content, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "DEBUG") {
		t.Errorf("debug log does not contain DEBUG level: %s", contentStr)
	}
	if !strings.Contains(contentStr, "debug message 123") {
		t.Errorf("debug log does not contain expected message: %s", contentStr)
	}
}

func TestJson(t *testing.T) {
	testDir := "/tmp/test_json"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "test",
		},
	}

	// Test JSON logging with a simple struct
	testData := struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}{
		Name: "John",
		Age:  30,
	}

	logmo.Json(testData)

	// Check if log file was created and contains JSON data
	logFilePath := logmo.getLogFilePath()
	content, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "DEBUG") {
		t.Errorf("JSON log does not contain DEBUG level: %s", contentStr)
	}
	if !strings.Contains(contentStr, "John") {
		t.Errorf("JSON log does not contain expected name: %s", contentStr)
	}
	if !strings.Contains(contentStr, "30") {
		t.Errorf("JSON log does not contain expected age: %s", contentStr)
	}
}

func TestJsonWithInvalidData(t *testing.T) {
	testDir := "/tmp/test_json_invalid"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "test",
		},
	}

	// Test JSON logging with data that can't be marshaled
	invalidData := make(chan int) // channels can't be marshaled to JSON

	logmo.Json(invalidData)

	// Check if warning was logged
	logFilePath := logmo.getLogFilePath()
	content, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "WARN") {
		t.Errorf("JSON error log does not contain WARN level: %s", contentStr)
	}
}

func TestInfo(t *testing.T) {
	testDir := "/tmp/test_info"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "test",
		},
	}

	// Test info logging
	logmo.Info("info message %s", "test")

	// Check if log file was created and contains info message
	logFilePath := logmo.getLogFilePath()
	content, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "ⓘ INFO") {
		t.Errorf("info log does not contain expected level: %s", contentStr)
	}
	if !strings.Contains(contentStr, "info message test") {
		t.Errorf("info log does not contain expected message: %s", contentStr)
	}
}

func TestWarn(t *testing.T) {
	testDir := "/tmp/test_warn"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "test",
		},
	}

	// Test warning logging
	logmo.Warn("warning message %d", 456)

	// Check if log file was created and contains warning message
	logFilePath := logmo.getLogFilePath()
	content, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "⚠️ WARN") {
		t.Errorf("warn log does not contain expected level: %s", contentStr)
	}
	if !strings.Contains(contentStr, "warning message 456") {
		t.Errorf("warn log does not contain expected message: %s", contentStr)
	}
}

func TestError(t *testing.T) {
	testDir := "/tmp/test_error"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "test",
		},
	}

	// Test error logging
	logmo.Error("error message %s", "critical")

	// Check if log file was created and contains error message
	logFilePath := logmo.getLogFilePath()
	content, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "❌ ERROR") {
		t.Errorf("error log does not contain expected level: %s", contentStr)
	}
	if !strings.Contains(contentStr, "error message critical") {
		t.Errorf("error log does not contain expected message: %s", contentStr)
	}
}

func TestFatal(t *testing.T) {
	testDir := "/tmp/test_fatal"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "test",
		},
	}

	// Test fatal logging - this should panic
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("fatal log did not panic")
		} else {
			expectedPanic := "❌❌❌ Fatal error occurred"
			if r != expectedPanic {
				t.Errorf("expected panic message '%s', got '%v'", expectedPanic, r)
			}
		}
	}()

	logmo.Fatal("fatal message %s", "test")
}

func TestTimestamp(t *testing.T) {
	// Test that timestamp function returns a properly formatted string
	ts := timestamp()

	// Check if timestamp contains expected format elements
	if !strings.Contains(ts, "|") {
		t.Errorf("timestamp should contain '|' separator: %s", ts)
	}

	// Parse the timestamp to ensure it's valid
	// The format is "2006Jan_2|15:04:05.000Z07|"
	parts := strings.Split(ts, "|")
	if len(parts) != 3 {
		t.Errorf("timestamp should have 3 parts separated by '|': %s", ts)
	}

	// Check if the middle part looks like a time
	timePart := parts[1]
	if len(timePart) < 8 { // HH:MM:SS minimum
		t.Errorf("time part should be at least 8 characters: %s", timePart)
	}
}

func TestPrint(t *testing.T) {
	// Test print function - this is mainly to ensure it doesn't crash
	// Since it prints to console, we can't easily verify the output
	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: "/tmp/test_print",
			Name:       "test",
		},
	}

	// This should not panic
	logmo.Print("print message %s", "test")
}

func TestLogmoOpts(t *testing.T) {
	// Test LogmoOpts struct
	opts := LogmoOpts{
		LogDirPath: "/test/path",
		Name:       "test_prefix",
	}

	if opts.LogDirPath != "/test/path" {
		t.Errorf("expected LogDirPath /test/path, got %s", opts.LogDirPath)
	}

	if opts.Name != "test_prefix" {
		t.Errorf("expected Name test_prefix, got %s", opts.Name)
	}
}

func TestLogmoStruct(t *testing.T) {
	// Test Logmo struct
	opts := LogmoOpts{
		LogDirPath: "/test/path",
		Name:       "test_prefix",
	}

	logmo := &Logmo{
		opts: opts,
	}

	if logmo.opts.LogDirPath != "/test/path" {
		t.Errorf("expected LogDirPath /test/path, got %s", logmo.opts.LogDirPath)
	}

	if logmo.opts.Name != "test_prefix" {
		t.Errorf("expected Name test_prefix, got %s", logmo.opts.Name)
	}
}

func TestConstants(t *testing.T) {
	// Test that constants are properly defined
	if DefaultLogDirPath != "_logs" {
		t.Errorf("expected DefaultLogDirPath _logs, got %s", DefaultLogDirPath)
	}

	if DefaultName != "logmo" {
		t.Errorf("expected DefaultName logmo, got %s", DefaultName)
	}
}

// Benchmark tests
func BenchmarkNew(b *testing.B) {
	for i := 0; i < b.N; i++ {
		opts := LogmoOpts{
			LogDirPath: "/tmp/benchmark_logs",
			Name:       "benchmark",
		}
		New(opts)
	}
	os.RemoveAll("/tmp/benchmark_logs")
}

func BenchmarkDebug(b *testing.B) {
	testDir := "/tmp/benchmark_debug"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		b.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "benchmark",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logmo.Debug("benchmark message %d", i)
	}
}

func BenchmarkInfo(b *testing.B) {
	testDir := "/tmp/benchmark_info"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		b.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "benchmark",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logmo.Info("benchmark message %d", i)
	}
}

func BenchmarkJson(b *testing.B) {
	testDir := "/tmp/benchmark_json"
	defer os.RemoveAll(testDir)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		b.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       "benchmark",
		},
	}

	testData := map[string]interface{}{
		"id":    1,
		"name":  "test",
		"value": 123.45,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logmo.Json(testData)
	}
}
