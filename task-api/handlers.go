package main

import (
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CreateTaskHandler handles POST /create-task requests
func CreateTaskHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		slog.Info("Received create-task request")

		var req CreateTaskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			slog.Error("Failed to bind JSON", "error", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		slog.Info("Create task request parsed",
			"reporter", req.Reporter,
			"name", req.Name,
			"description", req.Description)

		// Generate unique task ID
		taskID := uuid.New().String()
		currentTime := time.Now().Format(time.RFC3339)
		status := "PENDING"

		slog.Info("Generated task metadata",
			"task_id", taskID,
			"status", status,
			"timestamp", currentTime)

		// Insert into database
		query := `INSERT INTO tasks (id, reporter, name, description, status, created_at, updated_at)
		          VALUES (?, ?, ?, ?, ?, ?, ?)`

		_, err := db.Exec(query, taskID, req.Reporter, req.Name, req.Description, status, currentTime, currentTime)
		if err != nil {
			slog.Error("Failed to insert task into database",
				"error", err,
				"task_id", taskID)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
			return
		}

		slog.Info("Task created successfully", "task_id", taskID)

		response := CreateTaskResponse{
			TaskID: taskID,
		}
		c.JSON(http.StatusCreated, response)
	}
}

// GetTaskHandler handles GET /get-task/:task_id requests
func GetTaskHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		taskID := c.Param("task_id")
		slog.Info("Received get-task request", "task_id", taskID)

		query := `SELECT id, reporter, name, description, status, created_at, updated_at
		          FROM tasks WHERE id = ?`

		var task Task
		err := db.QueryRow(query, taskID).Scan(
			&task.ID,
			&task.Reporter,
			&task.Name,
			&task.Description,
			&task.Status,
			&task.CreatedAt,
			&task.UpdatedAt,
		)

		if err == sql.ErrNoRows {
			slog.Warn("Task not found", "task_id", taskID)
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
			return
		} else if err != nil {
			slog.Error("Failed to query task",
				"error", err,
				"task_id", taskID)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve task"})
			return
		}

		slog.Info("Task retrieved successfully",
			"task_id", taskID,
			"status", task.Status)

		c.JSON(http.StatusOK, task)
	}
}

// UpdateTaskStatusHandler handles PUT /update-task-status requests
func UpdateTaskStatusHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		slog.Info("Received update-task-status request")

		var req UpdateTaskStatusRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			slog.Error("Failed to bind JSON", "error", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		slog.Info("Update task status request parsed",
			"task_id", req.ID,
			"new_status", req.Status)

		currentTime := time.Now().Format(time.RFC3339)

		// Update the task status
		query := `UPDATE tasks SET status = ?, updated_at = ? WHERE id = ?`
		result, err := db.Exec(query, req.Status, currentTime, req.ID)
		if err != nil {
			slog.Error("Failed to update task status",
				"error", err,
				"task_id", req.ID)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task status"})
			return
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			slog.Error("Failed to get rows affected",
				"error", err,
				"task_id", req.ID)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify update"})
			return
		}

		if rowsAffected == 0 {
			slog.Warn("Task not found for update", "task_id", req.ID)
			c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
			return
		}

		slog.Info("Task status updated successfully",
			"task_id", req.ID,
			"new_status", req.Status)

		c.JSON(http.StatusOK, gin.H{"message": "Task status updated successfully"})
	}
}

// ListTasksHandler handles GET /list-tasks and GET /list-tasks/:status requests
func ListTasksHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Param("status")

		var query string
		var args []interface{}

		if status != "" {
			slog.Info("Received list-tasks request with status filter", "status", status)
			query = `SELECT id, reporter, name, description, status, created_at, updated_at
			         FROM tasks WHERE status = ?`
			args = append(args, status)
		} else {
			slog.Info("Received list-tasks request without status filter")
			query = `SELECT id, reporter, name, description, status, created_at, updated_at
			         FROM tasks`
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			slog.Error("Failed to query tasks",
				"error", err,
				"status_filter", status)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tasks"})
			return
		}
		defer rows.Close()

		var tasks []Task
		for rows.Next() {
			var task Task
			err := rows.Scan(
				&task.ID,
				&task.Reporter,
				&task.Name,
				&task.Description,
				&task.Status,
				&task.CreatedAt,
				&task.UpdatedAt,
			)
			if err != nil {
				slog.Error("Failed to scan task row", "error", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process tasks"})
				return
			}
			tasks = append(tasks, task)
		}

		if err = rows.Err(); err != nil {
			slog.Error("Error iterating task rows", "error", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tasks"})
			return
		}

		slog.Info("Tasks retrieved successfully",
			"count", len(tasks),
			"status_filter", status)

		response := ListTasksResponse{
			Items: tasks,
		}

		// Ensure we return an empty array instead of null if no tasks found
		if response.Items == nil {
			response.Items = []Task{}
		}

		c.JSON(http.StatusOK, response)
	}
}
