package main

// Task represents a task in the database
type Task struct {
	ID          string `json:"id" db:"id"`
	Reporter    string `json:"reporter" db:"reporter"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	Status      string `json:"status" db:"status"`
	CreatedAt   string `json:"created_at" db:"created_at"`
	UpdatedAt   string `json:"updated_at" db:"updated_at"`
}

// CreateTaskRequest represents the request body for creating a task
type CreateTaskRequest struct {
	Reporter    string `json:"reporter" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
}

// CreateTaskResponse represents the response for creating a task
type CreateTaskResponse struct {
	TaskID string `json:"task_id"`
}

// UpdateTaskStatusRequest represents the request body for updating task status
type UpdateTaskStatusRequest struct {
	ID     string `json:"id" binding:"required"`
	Status string `json:"status" binding:"required"`
}

// ListTasksResponse represents the response for listing tasks
type ListTasksResponse struct {
	Items []Task `json:"items"`
}
