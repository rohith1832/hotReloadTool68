package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/rohith1832/hotReload68/internal/manager"
	"github.com/rohith1832/hotReload68/internal/watcher"
)

func main() {
	var (
		root   string
		build  string
		execCmd string
		ext     string
		gitSync bool
		verbose bool
	)

	flag.StringVar(&root, "root", ".", "Directory to watch for file changes")
	flag.StringVar(&build, "build", "", "Command used to build the project")
	flag.StringVar(&execCmd, "exec", "", "Command used to run the built server")
	flag.StringVar(&ext, "ext", ".go,.tpl,.tmpl,.html", "Comma-separated list of file extensions to watch")
	flag.BoolVar(&gitSync, "git-sync", false, "Automatically commit and push changes after successful builds")
	flag.BoolVar(&verbose, "v", false, "Enable verbose logging")
	flag.Parse()

	// Setup logger
	level := slog.LevelInfo
	if verbose {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	
	absRoot, err := filepath.Abs(root)
	if err != nil {
		fmt.Printf("Error: invalid root path: %v\n", err)
		os.Exit(1)
	}

	if _, err := os.Stat(absRoot); os.IsNotExist(err) {
		fmt.Printf("Error: root path does not exist: %s\n", absRoot)
		os.Exit(1)
	}

	extensions := strings.Split(ext, ",")
	for i, e := range extensions {
		extensions[i] = strings.TrimSpace(e)
	}

	// Initialize components
	w, err := watcher.New(absRoot, logger, extensions)
	if err != nil {
		logger.Error("Failed to initialize watcher", "error", err)
		os.Exit(1)
	}
	defer w.Close()

	m := manager.New(logger)
	o := manager.NewOrchestrator(m, logger, build, execCmd, gitSync, w.Events, w.Errors)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Shutting down...")
		o.Shutdown()
		os.Exit(0)
	}()

	// Start watching
	if err := w.Start(); err != nil {
		logger.Error("Failed to start watcher", "error", err)
		os.Exit(1)
	}

	// Start orchestration loop
	o.Start()
}
