package logmo

import (
	"os"
	"path/filepath"
	"testing"
)

// createTestLogmo creates a Logmo instance for testing with a temporary directory
func createTestLogmo(t *testing.T, prefix string) (*Logmo, string) {
	t.Helper()

	testDir := filepath.Join(os.TempDir(), "test_logmo_"+prefix)

	// Ensure the test directory exists
	if err := os.MkdirAll(testDir, 0755); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	logmo := &Logmo{
		opts: LogmoOpts{
			LogDirPath: testDir,
			Name:       prefix,
		},
	}

	return logmo, testDir
}

// cleanupTestDir removes a test directory and logs any errors
func cleanupTestDir(t *testing.T, dir string) {
	t.Helper()

	if err := os.RemoveAll(dir); err != nil {
		t.Logf("warning: failed to remove test directory %s: %v", dir, err)
	}
}

// assertLogFileExists checks if a log file exists and contains expected content
func assertLogFileExists(t *testing.T, logmo *Logmo, expectedContains ...string) {
	t.Helper()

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
	for _, expected := range expectedContains {
		if !contains(contentStr, expected) {
			t.Errorf("log content does not contain expected text '%s': %s", expected, contentStr)
		}
	}
}

// contains is a simple helper to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			containsSubstring(s, substr))))
}

// containsSubstring checks if s contains substr (simplified version)
func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
