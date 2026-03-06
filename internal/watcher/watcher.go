package watcher

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
)

// Watcher monitors a directory for file changes.
type Watcher struct {
	watcher    *fsnotify.Watcher
	root       string
	logger     *slog.Logger
	Events     chan fsnotify.Event
	Errors     chan error
	ignore     []string
	extensions []string
}

// New creates a new Watcher for the given root directory.
func New(root string, logger *slog.Logger, extensions []string) (*Watcher, error) {
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create fsnotify watcher: %w", err)
	}

	return &Watcher{
		watcher:    fsWatcher,
		root:       root,
		logger:     logger,
		Events:     make(chan fsnotify.Event),
		Errors:     make(chan error),
		ignore:     []string{".git", "node_modules", "bin", "obj", ".idea", ".vscode", "tmp"},
		extensions: extensions,
	}, nil
}

// Start begins watching the root directory recursively.
func (w *Watcher) Start() error {
	// Walk the root and add all subdirectories to the watcher
	err := filepath.Walk(w.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			if w.shouldIgnore(path) {
				return filepath.SkipDir
			}
			w.logger.Debug("Adding directory to watcher", "path", path)
			if err := w.watcher.Add(path); err != nil {
				return fmt.Errorf("failed to add path %s to watcher: %w", path, err)
			}
		}
		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to walk directories: %w", err)
	}

	go w.watchLoop()
	return nil
}

func (w *Watcher) watchLoop() {
	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}

			// Handle folder creation
			if event.Has(fsnotify.Create) {
				info, err := os.Stat(event.Name)
				if err == nil && info.IsDir() {
					if !w.shouldIgnore(event.Name) {
						w.logger.Info("New directory detected, adding to watcher", "path", event.Name)
						_ = w.watcher.Add(event.Name)
					}
				}
			}

			// Do not trigger for hidden files or ignored paths
			if !w.shouldIgnore(event.Name) && !isTempFile(event.Name) {
				w.Events <- event
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			w.Errors <- err
		}
	}
}

func (w *Watcher) shouldIgnore(path string) bool {
	base := filepath.Base(path)
	if strings.HasPrefix(base, ".") && base != "." && base != ".." {
		return true
	}

	for _, ignore := range w.ignore {
		if strings.Contains(path, "/"+ignore+"/") || strings.HasSuffix(path, "/"+ignore) || base == ignore {
			return true
		}
	}

	// If it's a file and we have specific extensions, check them
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() && len(w.extensions) > 0 {
		ext := filepath.Ext(path)
		match := false
		for _, e := range w.extensions {
			if ext == e {
				match = true
				break
			}
		}
		if !match {
			return true
		}
	}

	return false
}

func isTempFile(path string) bool {
	base := filepath.Base(path)
	// Common editor temp file patterns
	return strings.HasSuffix(base, "~") || 
		   (strings.HasPrefix(base, ".") && strings.HasSuffix(base, ".swp")) ||
		   strings.HasSuffix(base, ".tmp")
}

// Close stops the watcher.
func (w *Watcher) Close() error {
	return w.watcher.Close()
}
