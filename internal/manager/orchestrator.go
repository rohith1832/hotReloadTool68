package manager

import (
	"log/slog"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Orchestrator coordinates events from the watcher and manages processes.
type Orchestrator struct {
	manager      *Manager
	logger       *slog.Logger
	buildCmd     string
	execCmd      string
	gitSync      bool
	debounceTime time.Duration
	
	currentBuild *Process
	currentExec  *Process
	
	events <-chan fsnotify.Event
	errors <-chan error
	
	lastStart    time.Time
	minRunTime   time.Duration // Protection against rapid restart loops
}

func NewOrchestrator(mgr *Manager, logger *slog.Logger, build, exec string, gitSync bool, events <-chan fsnotify.Event, errs <-chan error) *Orchestrator {
	return &Orchestrator{
		manager:      mgr,
		logger:       logger,
		buildCmd:     build,
		execCmd:      exec,
		gitSync:      gitSync,
		debounceTime: 200 * time.Millisecond,
		events:       events,
		errors:       errs,
		minRunTime:   1 * time.Second,
	}
}

// Start runs the orchestration loop.
func (o *Orchestrator) Start() {
	o.logger.Info("Starting hot reload orchestrator")
	
	// Trigger initial build and run
	o.reload()

	var timer *time.Timer
	for {
		select {
		case _, ok := <-o.events:
			if !ok {
				return
			}
			
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(o.debounceTime, func() {
				o.reload()
			})

		case err, ok := <-o.errors:
			if !ok {
				return
			}
			o.logger.Error("Watcher error", "error", err)
		}
	}
}

func (o *Orchestrator) reload() {
	// Cancel existing build if any
	if o.currentBuild != nil {
		o.logger.Info("Cancelling previous build")
		_ = o.currentBuild.Kill()
	}

	// Kill existing execution
	if o.currentExec != nil {
		o.logger.Info("Stopping running server")
		_ = o.currentExec.Kill()
		
		// Protection against rapid restart loops
		if time.Since(o.lastStart) < o.minRunTime {
			o.logger.Warn("Server crashed/restarted too quickly, waiting before next attempt", "wait", 1*time.Second)
			time.Sleep(1 * time.Second)
		}
	}

	// 1. Build
	if o.buildCmd != "" {
		o.logger.Info("Building project...")
		build, err := o.manager.RunCommand(o.buildCmd)
		if err != nil {
			o.logger.Error("Failed to start build", "error", err)
			return
		}
		o.currentBuild = build
		
		if err := build.Wait(); err != nil {
			o.logger.Error("Build failed", "error", err)
			o.currentBuild = nil
			return
		}
		o.currentBuild = nil
		o.logger.Info("Build successful")

		if o.gitSync {
			o.logger.Info("Starting auto-sync to Git...")
			go o.autoSyncGit()
		}
	}

	// 2. Exec
	if o.execCmd != "" {
		o.logger.Info("Starting server...")
		exec, err := o.manager.RunCommand(o.execCmd)
		if err != nil {
			o.logger.Error("Failed to start server", "error", err)
			return
		}
		o.currentExec = exec
		o.lastStart = time.Now()
	}
}

// Shutdown cleans up all processes.
func (o *Orchestrator) Shutdown() {
	if o.currentBuild != nil {
		_ = o.currentBuild.Kill()
	}
	if o.currentExec != nil {
		_ = o.currentExec.Kill()
	}
}

// autoSyncGit automatically stages, commits, and pushes changes to Git
func (o *Orchestrator) autoSyncGit() {
	o.logger.Debug("Running git sync")

	// 1. git add .
	addCmd, err := o.manager.RunCommand("git add .")
	if err == nil {
		_ = addCmd.Wait()
	}

	// 2. git commit (ignore error if nothing to commit)
	commitCmd, err := o.manager.RunCommand(`git commit -m "Auto-commit from hotreload"`)
	if err == nil {
		_ = commitCmd.Wait()
	}

	// 3. git push
	pushCmd, err := o.manager.RunCommand("git push")
	if err == nil {
		if err := pushCmd.Wait(); err != nil {
			o.logger.Error("Failed to push to git", "error", err)
			return
		}
	}
	o.logger.Info("Successfully pushed code to git repository")
}
