package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

const (
	sleepDuration      = 10 * time.Second
	taskTimeout        = 10 * time.Minute
	maxConcurrentTasks = 5
	workspaceDir       = "../tasks-workspace"
)

// AgentManager manages the lifecycle of agent tasks
type AgentManager struct {
	client       *TaskClient
	okChan       chan string
	failChan     chan string
	semaphore    chan struct{}
	logger       *slog.Logger
	shutdownChan chan os.Signal
	wg           sync.WaitGroup
}

// NewAgentManager creates a new agent manager instance
func NewAgentManager(apiBaseURL string, logger *slog.Logger) *AgentManager {
	return &AgentManager{
		client:       NewTaskClient(apiBaseURL, logger),
		okChan:       make(chan string, 100),
		failChan:     make(chan string, 100),
		semaphore:    make(chan struct{}, maxConcurrentTasks),
		logger:       logger,
		shutdownChan: make(chan os.Signal, 1),
	}
}

// Run starts the main processing loop
func (am *AgentManager) Run(ctx context.Context) error {
	am.logger.Info("Starting Agent Manager", "workspace", workspaceDir, "max_concurrent", maxConcurrentTasks)

	// Set up signal handling for graceful shutdown
	signal.Notify(am.shutdownChan, os.Interrupt, syscall.SIGTERM)

	// Create workspace directory if it doesn't exist
	if err := os.MkdirAll(workspaceDir, 0755); err != nil {
		am.logger.Error("Failed to create workspace directory", "error", err, "path", workspaceDir)
		return fmt.Errorf("failed to create workspace directory: %w", err)
	}

	am.logger.Info("Workspace directory ready", "path", workspaceDir)

	// Main processing loop
	for {
		select {
		case <-ctx.Done():
			am.logger.Info("Context cancelled, shutting down")
			return am.shutdown()
		case <-am.shutdownChan:
			am.logger.Info("Received shutdown signal")
			return am.shutdown()
		default:
			if err := am.processIteration(ctx); err != nil {
				am.logger.Error("Error in processing iteration", "error", err)
			}
		}
	}
}

// processIteration performs one complete iteration of the main loop
func (am *AgentManager) processIteration(ctx context.Context) error {
	// Step 1: Sleep 10 seconds
	am.logger.Debug("Sleeping before next iteration", "duration", sleepDuration)
	select {
	case <-time.After(sleepDuration):
		// Continue
	case <-ctx.Done():
		return ctx.Err()
	}

	// Step 2: Retrieve pending tasks
	am.logger.Info("Retrieving pending tasks")
	tasks, err := am.client.ListTasks("PENDING")
	if err != nil {
		am.logger.Error("Failed to retrieve pending tasks", "error", err)
		return err
	}

	am.logger.Info("Retrieved pending tasks", "count", len(tasks.Items))

	// Step 3: Distribute tasks to agents
	if len(tasks.Items) > 0 {
		am.distributeTasks(ctx, tasks.Items)
	}

	// Step 4: Update task status according to execution results
	am.updateTaskStatuses()

	return nil
}

// distributeTasks distributes tasks to agent processes
func (am *AgentManager) distributeTasks(ctx context.Context, tasks []Task) {
	am.logger.Info("Distributing tasks to agents", "count", len(tasks))

	for _, task := range tasks {
		select {
		case <-ctx.Done():
			am.logger.Info("Context cancelled during task distribution")
			return
		default:
			// Acquire semaphore slot (blocks if max concurrent tasks reached)
			am.semaphore <- struct{}{}

			// Update task status to IN_PROGRESS
			if err := am.client.UpdateTaskStatus(task.ID, "IN_PROGRESS"); err != nil {
				am.logger.Error("Failed to update task status to IN_PROGRESS",
					"task_id", task.ID,
					"task_name", task.Name,
					"error", err)
				<-am.semaphore // Release semaphore
				continue
			}

			am.logger.Info("Task status updated to IN_PROGRESS",
				"task_id", task.ID,
				"task_name", task.Name)

			// Launch agent in goroutine
			am.wg.Add(1)
			go am.runAgent(ctx, task)
		}
	}
}

// runAgent executes a single agent task
func (am *AgentManager) runAgent(ctx context.Context, task Task) {
	defer am.wg.Done()
	defer func() { <-am.semaphore }() // Release semaphore slot

	logger := am.logger.With(
		"task_id", task.ID,
		"task_name", task.Name,
		"reporter", task.Reporter,
	)

	logger.Info("Starting agent execution")

	// Create unique workspace folder
	timestamp := time.Now().Format("20060102-150405")
	taskDir := filepath.Join(workspaceDir, fmt.Sprintf("task-%s-%s", task.ID, timestamp))

	if err := os.MkdirAll(taskDir, 0755); err != nil {
		logger.Error("Failed to create task directory", "error", err, "path", taskDir)
		am.failChan <- task.ID
		return
	}

	logger.Info("Created task workspace", "path", taskDir)

	// Create context with timeout
	taskCtx, cancel := context.WithTimeout(ctx, taskTimeout)
	defer cancel()

	// Prepare and execute claude command
	cmd := exec.CommandContext(taskCtx, "claude",
		"--allowed-tools", "Write(/var/home/fmonari/fmlab/Projects/zencoder/tasks-workspace/**)",
		"--permission-mode", "dontAsk",
		"-p", task.Description)
	cmd.Dir = taskDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	logger.Info("Executing claude command", "description", task.Description, "timeout", taskTimeout)
	logger.Info(fmt.Sprintf("Command: %s", cmd))
	startTime := time.Now()
	err := cmd.Run()
	duration := time.Since(startTime)

	if err != nil {
		if taskCtx.Err() == context.DeadlineExceeded {
			logger.Error("Task execution timeout",
				"error", err,
				"duration", duration,
				"timeout", taskTimeout)
		} else {
			logger.Error("Task execution failed",
				"error", err,
				"duration", duration)
		}
		am.failChan <- task.ID
		return
	}

	logger.Info("Task execution completed successfully", "duration", duration)
	am.okChan <- task.ID
}

// updateTaskStatuses processes completed and failed tasks
func (am *AgentManager) updateTaskStatuses() {
	// Process successful tasks
	successCount := 0
	for {
		select {
		case taskID := <-am.okChan:
			if err := am.client.UpdateTaskStatus(taskID, "DONE"); err != nil {
				am.logger.Error("Failed to update successful task status",
					"task_id", taskID,
					"target_status", "DONE",
					"error", err)
			} else {
				am.logger.Info("Task marked as DONE", "task_id", taskID)
				successCount++
			}
		default:
			goto processFailed
		}
	}

processFailed:
	// Process failed tasks
	failureCount := 0
	for {
		select {
		case taskID := <-am.failChan:
			if err := am.client.UpdateTaskStatus(taskID, "PENDING"); err != nil {
				am.logger.Error("Failed to update failed task status",
					"task_id", taskID,
					"target_status", "PENDING",
					"error", err)
			} else {
				am.logger.Info("Task marked as PENDING (retry)", "task_id", taskID)
				failureCount++
			}
		default:
			goto done
		}
	}

done:
	if successCount > 0 || failureCount > 0 {
		am.logger.Info("Task status updates completed",
			"successful", successCount,
			"failed", failureCount)
	}
}

// shutdown performs graceful shutdown
func (am *AgentManager) shutdown() error {
	am.logger.Info("Initiating graceful shutdown")

	// Wait for all goroutines to finish (with timeout)
	done := make(chan struct{})
	go func() {
		am.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		am.logger.Info("All tasks completed")
	case <-time.After(30 * time.Second):
		am.logger.Warn("Shutdown timeout reached, some tasks may not have completed")
	}

	// Process remaining task updates
	am.updateTaskStatuses()

	am.logger.Info("Agent Manager shutdown complete")
	return nil
}

func main() {
	// Set up structured logging
	logLevel := &slog.LevelVar{}
	logLevel.Set(slog.LevelInfo)

	// Check for debug mode
	if os.Getenv("DEBUG") == "true" {
		logLevel.Set(slog.LevelDebug)
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	// Get API base URL from environment or use default
	apiBaseURL := os.Getenv("TASK_API_URL")
	if apiBaseURL == "" {
		apiBaseURL = "http://localhost:8080"
		logger.Info("Using default API URL", "url", apiBaseURL)
	}

	// Create and run agent manager
	manager := NewAgentManager(apiBaseURL, logger)

	ctx := context.Background()
	if err := manager.Run(ctx); err != nil {
		logger.Error("Agent Manager failed", "error", err)
		os.Exit(1)
	}
}
