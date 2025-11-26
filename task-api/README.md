# Task API

A HTTP REST API for submitting and managing tasks to be executed by AI agents.

## Features

- Create new tasks
- Retrieve task details
- Update task status
- List all tasks or filter by status
- Extensive structured logging using Go's `slog` package
- SQLite database backend

## Prerequisites

- Go 1.21 or later
- SQLite database at `../database/database.sqlite`

## Installation

```bash
cd task-api
go mod download
```

## Running the Server

```bash
go run .
```

The server will start on port 8080 by default. You can configure it using environment variables:

```bash
PORT=3000 DB_PATH=/path/to/database.sqlite go run .
```

## API Endpoints

### 1. Create Task

**Endpoint:** `POST /create-task`

**Request Body:**
```json
{
  "reporter": "user.name@company.domain",
  "name": "the name of the task",
  "description": "write a python function that prints 'hello world' to standard output"
}
```

**Response:**
```json
{
  "task_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Status Codes:**
- `201 Created` - Task created successfully
- `400 Bad Request` - Invalid request body
- `500 Internal Server Error` - Database error

### 2. Get Task

**Endpoint:** `GET /get-task/:task_id`

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "reporter": "user.name@company.domain",
  "name": "the name of the task",
  "description": "write a python function that prints 'hello world' to standard output",
  "status": "PENDING",
  "created_at": "2025-11-20T12:00:00Z",
  "updated_at": "2025-11-20T12:00:00Z"
}
```

**Status Codes:**
- `200 OK` - Task retrieved successfully
- `404 Not Found` - Task not found
- `500 Internal Server Error` - Database error

### 3. Update Task Status

**Endpoint:** `PUT /update-task-status`

**Request Body:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "IN_PROGRESS"
}
```

**Response:**
```json
{
  "message": "Task status updated successfully"
}
```

**Status Codes:**
- `200 OK` - Status updated successfully
- `400 Bad Request` - Invalid request body
- `404 Not Found` - Task not found
- `500 Internal Server Error` - Database error

### 4. List Tasks

**Endpoint:** `GET /list-tasks` or `GET /list-tasks/:status`

**Parameters:**
- `status` (optional) - Filter tasks by status (e.g., PENDING, IN_PROGRESS, COMPLETED)

**Response:**
```json
{
  "items": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "reporter": "user.name@company.domain",
      "name": "the name of the task",
      "description": "write a python function that prints 'hello world' to standard output",
      "status": "PENDING",
      "created_at": "2025-11-20T12:00:00Z",
      "updated_at": "2025-11-20T12:00:00Z"
    }
  ]
}
```

**Status Codes:**
- `200 OK` - Tasks retrieved successfully
- `500 Internal Server Error` - Database error

## Example Usage

### Create a task
```bash
curl -X POST http://localhost:8080/create-task \
  -H "Content-Type: application/json" \
  -d '{
    "reporter": "john.doe@example.com",
    "name": "Test Task",
    "description": "This is a test task"
  }'
```

### Get a task
```bash
curl http://localhost:8080/get-task/550e8400-e29b-41d4-a716-446655440000
```

### Update task status
```bash
curl -X PUT http://localhost:8080/update-task-status \
  -H "Content-Type: application/json" \
  -d '{
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "IN_PROGRESS"
  }'
```

### List all tasks
```bash
curl http://localhost:8080/list-tasks
```

### List tasks by status
```bash
curl http://localhost:8080/list-tasks/PENDING
```

## Logging

The API uses structured logging with the Go `slog` package. All logs are output in JSON format to stdout and include:

- Request details (method, path, client IP)
- Response status codes
- Database operations
- Errors and warnings

## Project Structure

```
task-api/
├── main.go          # Application entry point and server setup
├── handlers.go      # HTTP request handlers
├── models.go        # Data structures and types
├── database.go      # Database connection and initialization
├── go.mod           # Go module dependencies
└── README.md        # This file
```

## Database Schema

The API expects a SQLite database with the following schema:

```sql
CREATE TABLE tasks (
    id varchar(255) PRIMARY KEY,
    reporter varchar(255),
    name varchar(255),
    description TEXT,
    status varchar(64),
    created_at TEXT,
    updated_at TEXT
);
```
