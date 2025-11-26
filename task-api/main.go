package main

import (
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("Starting Task API server")

	// Database path - defaults to ../database/database.sqlite
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "../database/database.sqlite"
	}

	// Initialize database connection
	db, err := InitDB(dbPath)
	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Create Gin router
	router := gin.Default()

	// Add logging middleware
	router.Use(func(c *gin.Context) {
		slog.Info("Incoming request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"client_ip", c.ClientIP())
		c.Next()
		slog.Info("Request completed",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status())
	})

	// Register routes
	router.POST("/create-task", CreateTaskHandler(db))
	router.GET("/get-task/:task_id", GetTaskHandler(db))
	router.PUT("/update-task-status", UpdateTaskStatusHandler(db))
	router.GET("/list-tasks", ListTasksHandler(db))
	router.GET("/list-tasks/:status", ListTasksHandler(db))

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	slog.Info("Server configuration",
		"port", port,
		"database", dbPath)

	// Start server
	slog.Info("Starting HTTP server", "port", port)
	if err := router.Run(":" + port); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
