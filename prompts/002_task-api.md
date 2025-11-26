# API for agent task submissions

Implement a HTTP REST API for the submission of tasks to be executed later on by AI agents.
The API should use as database the SQLite database described in [001_database.md](./001_database.md).
Assume that the database exists already as `../dtabase/database.sqlite`.
The API should be implemented in Goland according to the Gin framework (see [documentation](https://gin-gonic.com/en/docs/).
The implementation should include extensive logging. 
For logging use the golang package [slog](https://pkg.go.dev/log/slog). 
Put the code in the folder `../task-api`.
The API should have the following methods.

## create-task
`create-task` should accept POST requests having the following JSON schema.
```json
{
  "$schema": "http://json-schema.org/draft-04/schema#",
  "type": "object",
  "properties": {
    "reporter": {
      "type": "string"
    },
    "name": {
      "type": "string"
    },
    "description": {
      "type": "string"
    }
  },
  "required": [
    "reporter",
    "name",
    "description"
  ]
}
```
A request example follows.
```json
{
  "reporter": "user.name@company.domain",
  "name": "the name of the task",
  "description": "write a python function that prints 'hello world' to standard output"
}
```
For each request the API should generate a unique random task id (task_id), a creation time (create_time) corresponding to the current time, and
an update time (update_time) corresponsing to the current time. Furthermore, it should insert the data in the backend database according to queries similar to the following.
```sqlite
INSERT INTO tasks (id,reporter,name,description,status,created_at,updated_at)
VALUES 
   (task_id,"user.name@company.domain","write a python function that prints 'hello world' to standard output","PENDING",create_time,update_time),
```
After inserting the data in the database, it shoud return a JSON response containing the id of the newly created task. An exmaple of response follows.
```json
{
	"task_id": "task_id"
}
```
## get-task/task_id
`get-task/{task_id}` should accept GET requets and return resposes containing the meta-data of the task with `id` equal to parameter `task_id`.
For each request the API should do the follwing actions.
It should retrieve the task metadata according to queries similar to the one depicted here below.
```sqlite
SELECT * FROM tasks WHERE id=task_id
```
It should return responses following the schema below.
```json
{
  "$schema": "http://json-schema.org/draft-04/schema#",
  "type": "object",
  "properties": {
    "reporter": {
      "type": "string"
    },
    "name": {
      "type": "string"
    },
    "description": {
      "type": "string"
    },
    "id": {
      "type": "string"
    },
    "status": {
      "type": "string"
    },
    "created_at": {
      "type": "string"
    },
    "updated_at": {
      "type": "string"
    }
  },
  "required": [
    "reporter",
    "name",
    "description",
    "id",
    "status",
    "created_at",
    "updated_at"
  ]
}
```
A response example follows.
```json
{
  "reporter": "user.name@company.domain",
  "name": "the name of the task",
  "description": "write a python function that prints 'hello world' to standard output",
  "id": "1234xyz",
  "status": "PENDING",
  "created_at": "2025-11-20T12:00:00",
  "updated_at": "2025-11-20T13:00:00"
}
```

## update-task-status
`update-task-status` should accept PUT request containing statu updates for a specific task. 
The requests should be provided in JSON format and follow this JSON schema.
```json
{
  "$schema": "http://json-schema.org/draft-04/schema#",
  "type": "object",
  "properties": {
    "id": {
      "type": "string"
    },
    "status": {
      "type": "string"
    }
  },
  "required": [
    "id",
    "status"
  ]
}
```

An example request follows.
```json
{
"id":"1234xyz",
"status":"IN_PROGRESS",
}
```

For each request the API should update the task status in the database with the new value (`IN_PROGRESS` in the provided request example) 
according to the queries similar to the one below.
Each task is identified by its `id` (`1234xyz` in the provided example).
```sqlite
UPDATE tasks
   SET status = "IN_PROGRESS"
WHERE id = "1234xyz";
```

## list-tasks/status
`list-tasks/{status}` should accept GET requets and return resposes containing lists where each item contains the metadata of a task.
The response should follow the JSON schema below.
```json
{
  "$schema": "http://json-schema.org/draft-04/schema#",
  "type": "object",
  "properties": {
    "items": {
      "type": "array",
      "items": [
        {
          "type": "object",
          "properties": {
            "reporter": {
              "type": "string"
            },
            "name": {
              "type": "string"
            },
            "description": {
              "type": "string"
            },
            "id": {
              "type": "string"
            },
            "status": {
              "type": "string"
            },
            "created_at": {
              "type": "string"
            },
            "updated_at": {
              "type": "string"
            }
          },
          "required": [
            "reporter",
            "name",
            "description",
            "id",
            "status",
            "created_at",
            "updated_at"
          ]
        }
      ]
    }
  },
  "required": [
    "items"
  ]
}
```

An example response is as follows.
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

The API should retrieve the tasks from the database differently depending on the fact that the `status` parameter is provided or not provided.

### `status` parameter is provided
If the status parameter is provided, only the tasks with status equal to the given value (`status_value`) should be retrieved. 
The database query should be similar to the following.
```sqlite
SELECT * FROM tasks WHERE status="status_value"
```

### `status` parameter is not provided
If the status parameter is not provided, all tasks should be retrieved.
The database query should be similar to the one below.
```sqlite
SELECT * FROM tasks
```
