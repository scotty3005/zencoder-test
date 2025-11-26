# Agent Manager

A Go-based process manager for creating and managing AI agents that undertake specific tasks using Claude AI.

## Overview

The Agent Manager runs in a continuous loop, performing the following actions:

1. Sleep for 10 seconds to avoid busy loops
2. Retrieve pending tasks from the Task API
3. Distribute tasks to Claude AI agents running in isolated workspaces
4. Update task status based on execution results

## Features

- **Concurrent Task Processing**: Supports up to 5 concurrent agent tasks
- **Task Timeout Management**: Each task has a maximum execution time of 10 minutes
- **Extensive Logging**: Uses Go's structured logging package (`slog`) for detailed logging
- **Graceful Shutdown**: Handles interrupt signals and waits for running tasks to complete
- **Isolated Workspaces**: Each task runs in its own uniquely named directory
- **Automatic Status Updates**: Tasks are automatically updated to DONE (success) or PENDING (retry on failure)

## Requirements

- Go 1.23 or higher
- Claude CLI installed and available in PATH
- Access to the Task API (HTTP REST API)

## Configuration

The application is configured via environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `TASK_API_URL` | Base URL for the Task API | `http://localhost:8080` |
| `WORKSPACE_DIR` | Directory for task workspaces | `../tasks-workspace` |
| `SLEEP_DURATION` | Sleep duration between iterations | `10s` |
| `TASK_TIMEOUT` | Maximum time for task execution | `10m` |
| `MAX_CONCURRENT_TASKS` | Maximum concurrent tasks | `5` |
| `DEBUG` | Enable debug logging | `false` |

## Installation

```bash
# Clone the repository
cd /path/to/agent-manager

# Build the application
go build -o agent-manager

# Or run directly
go run .
```

## Usage

### Basic Usage

```bash
# Run with default settings
./agent-manager

# Run with custom API URL
TASK_API_URL=http://api.example.com:8080 ./agent-manager

# Run with debug logging
DEBUG=true ./agent-manager
```

### Configuration Examples

```bash
# Custom configuration
TASK_API_URL=http://localhost:3000 \
WORKSPACE_DIR=/tmp/agent-tasks \
MAX_CONCURRENT_TASKS=10 \
TASK_TIMEOUT=15m \
./agent-manager
```

### Running in Production

```bash
# As a systemd service (example unit file)
# /etc/systemd/system/agent-manager.service

[Unit]
Description=Agent Manager Service
After=network.target

[Service]
Type=simple
User=agent-manager
WorkingDirectory=/opt/agent-manager
Environment="TASK_API_URL=http://localhost:8080"
Environment="DEBUG=false"
ExecStart=/opt/agent-manager/agent-manager
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

## API Integration

The Agent Manager integrates with the Task API using the following endpoints:

### List Tasks
```
GET /list-tasks/{status}
```

Retrieves tasks with the specified status. Example response:

```json
{
  "items": [
    {
      "reporter": "user.name@company.domain",
      "name": "the name of the task",
      "description": "write a python function that prints 'hello world' to standard output",
      "id": "1234xyz",
      "status": "PENDING",
      "created_at": "2025-11-20T12:00:00",
      "updated_at": "2025-11-20T13:00:00"
    }
  ]
}
```

### Update Task Status
```
POST /update-task-status?task_id={task_id}
Content-Type: application/json

{
  "status": "DONE"
}
```

Updates the status of a specific task.

## Task Workflow

1. **Task Retrieval**: The manager queries the API for tasks with status `PENDING`
2. **Status Update**: Task status is updated to `IN_PROGRESS` before execution
3. **Workspace Creation**: A unique workspace directory is created: `task-{id}-{timestamp}`
4. **Agent Execution**: Claude CLI is invoked with the task description
5. **Result Handling**:
   - **Success**: Task status updated to `DONE`
   - **Failure/Timeout**: Task status updated to `PENDING` (for retry)

## Logging

The application uses structured JSON logging with the following log levels:

- **INFO**: Normal operational messages
- **DEBUG**: Detailed debugging information (enable with `DEBUG=true`)
- **ERROR**: Error conditions that don't stop execution
- **WARN**: Warning conditions

Example log output:

```json
{"time":"2025-11-24T10:00:00Z","level":"INFO","msg":"Starting Agent Manager","workspace":"../tasks-workspace","max_concurrent":5}
{"time":"2025-11-24T10:00:10Z","level":"INFO","msg":"Retrieving pending tasks"}
{"time":"2025-11-24T10:00:11Z","level":"INFO","msg":"Retrieved pending tasks","count":3}
{"time":"2025-11-24T10:00:11Z","level":"INFO","msg":"Task status updated to IN_PROGRESS","task_id":"1234xyz","task_name":"Python Hello World"}
{"time":"2025-11-24T10:00:11Z","level":"INFO","msg":"Starting agent execution","task_id":"1234xyz"}
{"time":"2025-11-24T10:05:23Z","level":"INFO","msg":"Task execution completed successfully","task_id":"1234xyz","duration":"5m12s"}
{"time":"2025-11-24T10:05:23Z","level":"INFO","msg":"Task marked as DONE","task_id":"1234xyz"}
```

## Error Handling

- **API Errors**: Logged and the iteration continues
- **Task Creation Errors**: Task marked as failed and will be retried
- **Task Timeout**: After 10 minutes, the task is killed and marked for retry
- **Claude CLI Errors**: Task marked as failed and status reset to `PENDING`

## Graceful Shutdown

The application handles `SIGINT` and `SIGTERM` signals:

1. Stops accepting new tasks
2. Waits for running tasks to complete (max 30 seconds)
3. Updates status for any completed tasks
4. Exits cleanly

```bash
# Send interrupt signal
kill -SIGINT <pid>

# Or use Ctrl+C
```

## Development

### Project Structure

```
agent-manager/
├── main.go          # Main application logic and loop
├── task_client.go   # HTTP client for Task API
├── config.go        # Configuration management
├── go.mod           # Go module definition
└── README.md        # This file
```

### Building

```bash
# Build for current platform
go build -o agent-manager

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o agent-manager-linux

# Build with version info
go build -ldflags "-X main.Version=1.0.0" -o agent-manager
```

### Testing

```bash
# Run tests (when available)
go test ./...

# Run with race detector
go test -race ./...
```

## Troubleshooting

### Common Issues

1. **Claude CLI not found**
   - Ensure Claude CLI is installed and in your PATH
   - Test: `claude --version`

2. **Workspace permission errors**
   - Ensure the workspace directory is writable
   - Check: `ls -la ../tasks-workspace`

3. **API connection errors**
   - Verify the Task API is running
   - Check: `curl http://localhost:8080/list-tasks/PENDING`

4. **Tasks timing out**
   - Increase `TASK_TIMEOUT` environment variable
   - Example: `TASK_TIMEOUT=20m ./agent-manager`

### Debug Mode

Enable debug logging for detailed information:

```bash
DEBUG=true ./agent-manager
```

This will show:
- All HTTP requests and responses
- Detailed task execution information
- Workspace creation details
- Status update operations

## License

Copyright (c) 2025 ZenCoder
