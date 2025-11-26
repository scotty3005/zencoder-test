package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds the configuration for the agent manager
type Config struct {
	APIBaseURL         string
	WorkspaceDir       string
	SleepDuration      time.Duration
	TaskTimeout        time.Duration
	MaxConcurrentTasks int
	Debug              bool
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() (*Config, error) {
	cfg := &Config{
		APIBaseURL:         getEnv("TASK_API_URL", "http://localhost:8080"),
		WorkspaceDir:       getEnv("WORKSPACE_DIR", "../tasks-workspace"),
		SleepDuration:      getDurationEnv("SLEEP_DURATION", 10*time.Second),
		TaskTimeout:        getDurationEnv("TASK_TIMEOUT", 10*time.Minute),
		MaxConcurrentTasks: getIntEnv("MAX_CONCURRENT_TASKS", 5),
		Debug:              getEnv("DEBUG", "false") == "true",
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.APIBaseURL == "" {
		return fmt.Errorf("API base URL cannot be empty")
	}
	if c.WorkspaceDir == "" {
		return fmt.Errorf("workspace directory cannot be empty")
	}
	if c.SleepDuration < 0 {
		return fmt.Errorf("sleep duration cannot be negative")
	}
	if c.TaskTimeout <= 0 {
		return fmt.Errorf("task timeout must be positive")
	}
	if c.MaxConcurrentTasks <= 0 {
		return fmt.Errorf("max concurrent tasks must be positive")
	}
	return nil
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getIntEnv retrieves an integer environment variable or returns a default value
func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getDurationEnv retrieves a duration environment variable or returns a default value
func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
