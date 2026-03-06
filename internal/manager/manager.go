package manager

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// Process represents a running command.
type Process struct {
	cmd    *exec.Cmd
	ctx    context.Context
	cancel context.CancelFunc
}

// Manager handles the lifecycle of build and run processes.
type Manager struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *Manager {
	return &Manager{logger: logger}
}

// RunCommand starts a command and returns a Process handle.
// It sets up a new process group to allow killing child processes.
func (m *Manager) RunCommand(cmdStr string) (*Process, error) {
	m.logger.Info("Starting command", "cmd", cmdStr)
	
	args := strings.Fields(cmdStr)
	if len(args) == 0 {
		return nil, fmt.Errorf("empty command")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	
	// Create a new process group
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	
	// Stream output directly
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to start command: %w", err)
	}

	return &Process{
		cmd:    cmd,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

// Kill terminates the process and its entire process group using a SIGTERM-wait-SIGKILL sequence.
func (p *Process) Kill() error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}

	p.cancel()

	// Find the process group ID
	pgid, err := syscall.Getpgid(p.cmd.Process.Pid)
	if err != nil {
		// Fallback if pgid lookup fails
		_ = p.cmd.Process.Kill()
		_ = p.cmd.Wait()
		return nil
	}

	// 1. Try SIGTERM first (be nice)
	_ = syscall.Kill(-pgid, syscall.SIGTERM)

	// 2. Wait a brief moment or until process exits
	done := make(chan error, 1)
	go func() {
		done <- p.cmd.Wait()
	}()

	select {
	case <-done:
		return nil
	case <-time.After(500 * time.Millisecond):
		// 3. Fallback to SIGKILL (be stubborn/firm)
		_ = syscall.Kill(-pgid, syscall.SIGKILL)
		<-done // Ensure we wait for it to avoid zombies
	}

	return nil
}

// Wait waits for the process to exit and returns the error.
func (p *Process) Wait() error {
	return p.cmd.Wait()
}
