package watcher

import (
	"log/slog"
	"os"
	"testing"
)

func TestShouldIgnore(t *testing.T) {
	// Create a dummy logger
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	
	// Create a watcher with some standard ignore rules and just watching .go files
	w, err := New(".", logger, []string{".go"})
	if err != nil {
		t.Fatalf("Failed to create watcher: %v", err)
	}
	defer w.Close()

	tests := []struct {
		path     string
		expected bool
	}{
		{".git/config", true},
		{"node_modules/express/index.js", true},
		{"bin/server", true},
		{"main.go", false},
		{"internal/watcher/watcher.go", false},
		{"tmp/build.log", true},
		{".hidden_file", true},
	}

	for _, tc := range tests {
		result := w.shouldIgnore(tc.path)
		if result != tc.expected {
			t.Errorf("Path '%s': expected ignore=%v, got ignore=%v", tc.path, tc.expected, result)
		}
	}
}

func TestIsTempFile(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"main.go~", true},
		{".main.go.swp", true},
		{"build.tmp", true},
		{"main.go", false},
		{".env", false}, // it's a hidden file, but isTempFile handles suffixes
	}

	for _, tc := range tests {
		result := isTempFile(tc.path)
		if result != tc.expected {
			t.Errorf("Path '%s': expected isTempFile=%v, got isTempFile=%v", tc.path, tc.expected, result)
		}
	}
}
