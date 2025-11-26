package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// Task represents a task entity from the API
type Task struct {
	ID          string    `json:"id"`
	Reporter    string    `json:"reporter"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TaskListResponse represents the response from list-tasks endpoint
type TaskListResponse struct {
	Items []Task `json:"items"`
}

// UpdateTaskStatusRequest represents the request body for updating task status
type UpdateTaskStatusRequest struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// TaskClient handles communication with the Task API
type TaskClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *slog.Logger
}

// NewTaskClient creates a new task API client
func NewTaskClient(baseURL string, logger *slog.Logger) *TaskClient {
	return &TaskClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger,
	}
}

// ListTasks retrieves tasks with the specified status
func (tc *TaskClient) ListTasks(status string) (*TaskListResponse, error) {
	url := fmt.Sprintf("%s/list-tasks/%s", tc.baseURL, status)

	tc.logger.Debug("Sending request to list tasks",
		"url", url,
		"status", status)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := tc.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		tc.logger.Error("List tasks request failed",
			"status_code", resp.StatusCode,
			"response_body", string(body))
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	var taskList TaskListResponse
	if err := json.Unmarshal(body, &taskList); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	tc.logger.Debug("Successfully retrieved tasks",
		"status", status,
		"count", len(taskList.Items))

	return &taskList, nil
}

// UpdateTaskStatus updates the status of a task
func (tc *TaskClient) UpdateTaskStatus(taskID, status string) error {
	url := fmt.Sprintf("%s/update-task-status", tc.baseURL)

	tc.logger.Debug("Sending request to update task status",
		"url", url,
		"task_id", taskID,
		"new_status", status)

	// Prepare request body
	requestBody := UpdateTaskStatusRequest{
		ID: taskID,
		Status: status,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Create request
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Add task ID to query parameter or header (adjust based on actual API)
	//q := req.URL.Query()
	//q.Add("task_id", taskID)
	//req.URL.RawQuery = q.Encode()

	// Send request
	resp, err := tc.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		tc.logger.Error("Update task status request failed",
			"task_id", taskID,
			"status_code", resp.StatusCode,
			"response_body", string(body))
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	tc.logger.Debug("Successfully updated task status",
		"task_id", taskID,
		"new_status", status)

	return nil
}
