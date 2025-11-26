package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Create the tasks table
	createTableQuery := `
	CREATE TABLE tasks (
		id TEXT PRIMARY KEY,
		reporter TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		status TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`

	_, err = db.Exec(createTableQuery)
	if err != nil {
		t.Fatalf("Failed to create tasks table: %v", err)
	}

	return db
}

// setupRouter creates a Gin router in test mode
func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// TestCreateTaskHandler_Success tests successful task creation
func TestCreateTaskHandler_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	router := setupRouter()
	router.POST("/create-task", CreateTaskHandler(db))

	requestBody := CreateTaskRequest{
		Reporter:    "user.name@company.domain",
		Name:        "Test Task",
		Description: "This is a test task description",
	}

	jsonBody, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("POST", "/create-task", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert status code
	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code %d, got %d", http.StatusCreated, w.Code)
	}

	// Parse response
	var response CreateTaskResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify task_id is not empty
	if response.TaskID == "" {
		t.Error("Expected non-empty task_id in response")
	}

	// Verify task was inserted into database
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM tasks WHERE id = ?", response.TaskID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query database: %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 task in database, found %d", count)
	}

	// Verify task fields
	var task Task
	err = db.QueryRow("SELECT id, reporter, name, description, status FROM tasks WHERE id = ?",
		response.TaskID).Scan(&task.ID, &task.Reporter, &task.Name, &task.Description, &task.Status)
	if err != nil {
		t.Fatalf("Failed to retrieve task: %v", err)
	}

	if task.Reporter != requestBody.Reporter {
		t.Errorf("Expected reporter %s, got %s", requestBody.Reporter, task.Reporter)
	}
	if task.Name != requestBody.Name {
		t.Errorf("Expected name %s, got %s", requestBody.Name, task.Name)
	}
	if task.Description != requestBody.Description {
		t.Errorf("Expected description %s, got %s", requestBody.Description, task.Description)
	}
	if task.Status != "PENDING" {
		t.Errorf("Expected status PENDING, got %s", task.Status)
	}
}

// TestCreateTaskHandler_MissingFields tests request with missing required fields
func TestCreateTaskHandler_MissingFields(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	router := setupRouter()
	router.POST("/create-task", CreateTaskHandler(db))

	testCases := []struct {
		name        string
		requestBody interface{}
	}{
		{
			name: "Missing reporter",
			requestBody: map[string]string{
				"name":        "Test Task",
				"description": "Test Description",
			},
		},
		{
			name: "Missing name",
			requestBody: map[string]string{
				"reporter":    "user@example.com",
				"description": "Test Description",
			},
		},
		{
			name: "Missing description",
			requestBody: map[string]string{
				"reporter": "user@example.com",
				"name":     "Test Task",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tc.requestBody)
			req, _ := http.NewRequest("POST", "/create-task", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

// TestCreateTaskHandler_InvalidJSON tests request with invalid JSON
func TestCreateTaskHandler_InvalidJSON(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	router := setupRouter()
	router.POST("/create-task", CreateTaskHandler(db))

	req, _ := http.NewRequest("POST", "/create-task", bytes.NewBufferString("{invalid json}"))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestGetTaskHandler_Success tests successful task retrieval
func TestGetTaskHandler_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert a test task
	taskID := "test-task-123"
	currentTime := time.Now().Format(time.RFC3339)
	_, err := db.Exec(
		"INSERT INTO tasks (id, reporter, name, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		taskID, "user@example.com", "Test Task", "Test Description", "PENDING", currentTime, currentTime,
	)
	if err != nil {
		t.Fatalf("Failed to insert test task: %v", err)
	}

	router := setupRouter()
	router.GET("/get-task/:task_id", GetTaskHandler(db))

	req, _ := http.NewRequest("GET", "/get-task/"+taskID, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var task Task
	err = json.Unmarshal(w.Body.Bytes(), &task)
	if err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify task fields
	if task.ID != taskID {
		t.Errorf("Expected ID %s, got %s", taskID, task.ID)
	}
	if task.Reporter != "user@example.com" {
		t.Errorf("Expected reporter user@example.com, got %s", task.Reporter)
	}
	if task.Name != "Test Task" {
		t.Errorf("Expected name 'Test Task', got %s", task.Name)
	}
	if task.Description != "Test Description" {
		t.Errorf("Expected description 'Test Description', got %s", task.Description)
	}
	if task.Status != "PENDING" {
		t.Errorf("Expected status PENDING, got %s", task.Status)
	}
	if task.CreatedAt != currentTime {
		t.Errorf("Expected created_at %s, got %s", currentTime, task.CreatedAt)
	}
	if task.UpdatedAt != currentTime {
		t.Errorf("Expected updated_at %s, got %s", currentTime, task.UpdatedAt)
	}
}

// TestGetTaskHandler_NotFound tests retrieval of non-existent task
func TestGetTaskHandler_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	router := setupRouter()
	router.GET("/get-task/:task_id", GetTaskHandler(db))

	req, _ := http.NewRequest("GET", "/get-task/nonexistent-task-id", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, w.Code)
	}
}

// TestUpdateTaskStatusHandler_Success tests successful status update
func TestUpdateTaskStatusHandler_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert a test task
	taskID := "test-task-456"
	currentTime := time.Now().Format(time.RFC3339)
	_, err := db.Exec(
		"INSERT INTO tasks (id, reporter, name, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		taskID, "user@example.com", "Test Task", "Test Description", "PENDING", currentTime, currentTime,
	)
	if err != nil {
		t.Fatalf("Failed to insert test task: %v", err)
	}

	router := setupRouter()
	router.PUT("/update-task-status", UpdateTaskStatusHandler(db))

	requestBody := UpdateTaskStatusRequest{
		ID:     taskID,
		Status: "IN_PROGRESS",
	}

	jsonBody, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("PUT", "/update-task-status", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Verify status was updated in database
	var status string
	var updatedAt string
	err = db.QueryRow("SELECT status, updated_at FROM tasks WHERE id = ?", taskID).Scan(&status, &updatedAt)
	if err != nil {
		t.Fatalf("Failed to query task: %v", err)
	}

	if status != "IN_PROGRESS" {
		t.Errorf("Expected status IN_PROGRESS, got %s", status)
	}

	// Verify updated_at was changed (allow for same second if milliseconds differ)
	// Parse both timestamps to compare
	createdTime, err := time.Parse(time.RFC3339, currentTime)
	if err != nil {
		t.Fatalf("Failed to parse created time: %v", err)
	}
	updatedTime, err := time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		t.Fatalf("Failed to parse updated time: %v", err)
	}

	// updated_at should be equal to or after created_at
	if updatedTime.Before(createdTime) {
		t.Errorf("Expected updated_at (%s) to be equal to or after created_at (%s)", updatedAt, currentTime)
	}
}

// TestUpdateTaskStatusHandler_TaskNotFound tests updating non-existent task
func TestUpdateTaskStatusHandler_TaskNotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	router := setupRouter()
	router.PUT("/update-task-status", UpdateTaskStatusHandler(db))

	requestBody := UpdateTaskStatusRequest{
		ID:     "nonexistent-task",
		Status: "IN_PROGRESS",
	}

	jsonBody, _ := json.Marshal(requestBody)
	req, _ := http.NewRequest("PUT", "/update-task-status", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, w.Code)
	}
}

// TestUpdateTaskStatusHandler_MissingFields tests request with missing fields
func TestUpdateTaskStatusHandler_MissingFields(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	router := setupRouter()
	router.PUT("/update-task-status", UpdateTaskStatusHandler(db))

	testCases := []struct {
		name        string
		requestBody interface{}
	}{
		{
			name: "Missing id",
			requestBody: map[string]string{
				"status": "IN_PROGRESS",
			},
		},
		{
			name: "Missing status",
			requestBody: map[string]string{
				"id": "test-task-id",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tc.requestBody)
			req, _ := http.NewRequest("PUT", "/update-task-status", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

// TestListTasksHandler_WithoutStatusFilter tests listing all tasks
func TestListTasksHandler_WithoutStatusFilter(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert multiple test tasks
	currentTime := time.Now().Format(time.RFC3339)
	tasks := []struct {
		id     string
		status string
	}{
		{"task-1", "PENDING"},
		{"task-2", "IN_PROGRESS"},
		{"task-3", "COMPLETED"},
	}

	for _, task := range tasks {
		_, err := db.Exec(
			"INSERT INTO tasks (id, reporter, name, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			task.id, "user@example.com", "Test Task", "Test Description", task.status, currentTime, currentTime,
		)
		if err != nil {
			t.Fatalf("Failed to insert test task: %v", err)
		}
	}

	router := setupRouter()
	router.GET("/list-tasks", ListTasksHandler(db))

	req, _ := http.NewRequest("GET", "/list-tasks", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var response ListTasksResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify all tasks are returned
	if len(response.Items) != 3 {
		t.Errorf("Expected 3 tasks, got %d", len(response.Items))
	}
}

// TestListTasksHandler_WithStatusFilter tests listing tasks with status filter
func TestListTasksHandler_WithStatusFilter(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert multiple test tasks
	currentTime := time.Now().Format(time.RFC3339)
	tasks := []struct {
		id     string
		status string
	}{
		{"task-1", "PENDING"},
		{"task-2", "PENDING"},
		{"task-3", "IN_PROGRESS"},
		{"task-4", "COMPLETED"},
	}

	for _, task := range tasks {
		_, err := db.Exec(
			"INSERT INTO tasks (id, reporter, name, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			task.id, "user@example.com", "Test Task", "Test Description", task.status, currentTime, currentTime,
		)
		if err != nil {
			t.Fatalf("Failed to insert test task: %v", err)
		}
	}

	router := setupRouter()
	router.GET("/list-tasks/:status", ListTasksHandler(db))

	req, _ := http.NewRequest("GET", "/list-tasks/PENDING", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var response ListTasksResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify only PENDING tasks are returned
	if len(response.Items) != 2 {
		t.Errorf("Expected 2 PENDING tasks, got %d", len(response.Items))
	}

	// Verify all returned tasks have PENDING status
	for _, task := range response.Items {
		if task.Status != "PENDING" {
			t.Errorf("Expected all tasks to have PENDING status, found %s", task.Status)
		}
	}
}

// TestListTasksHandler_EmptyResult tests listing when no tasks exist
func TestListTasksHandler_EmptyResult(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	router := setupRouter()
	router.GET("/list-tasks", ListTasksHandler(db))

	req, _ := http.NewRequest("GET", "/list-tasks", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var response ListTasksResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify empty array is returned (not null)
	if response.Items == nil {
		t.Error("Expected empty array, got null")
	}
	if len(response.Items) != 0 {
		t.Errorf("Expected 0 tasks, got %d", len(response.Items))
	}
}

// TestListTasksHandler_NoMatchingStatus tests filtering with status that has no matches
func TestListTasksHandler_NoMatchingStatus(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Insert a test task with PENDING status
	currentTime := time.Now().Format(time.RFC3339)
	_, err := db.Exec(
		"INSERT INTO tasks (id, reporter, name, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"task-1", "user@example.com", "Test Task", "Test Description", "PENDING", currentTime, currentTime,
	)
	if err != nil {
		t.Fatalf("Failed to insert test task: %v", err)
	}

	router := setupRouter()
	router.GET("/list-tasks/:status", ListTasksHandler(db))

	// Request tasks with COMPLETED status (which doesn't exist)
	req, _ := http.NewRequest("GET", "/list-tasks/COMPLETED", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assert status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}

	// Parse response
	var response ListTasksResponse
	err = json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify empty array is returned
	if len(response.Items) != 0 {
		t.Errorf("Expected 0 tasks, got %d", len(response.Items))
	}
}

// TestMain runs before all tests to set up logging
func TestMain(m *testing.M) {
	// Disable logging during tests to keep output clean
	os.Setenv("GIN_MODE", "test")
	os.Exit(m.Run())
}
