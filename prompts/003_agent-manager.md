# Agent Manager

Implement in Golang a process for creating AI agents for undertaking specifc tasks.
The implementation should include extensive logging. 
For logging use the golang package [slog](https://pkg.go.dev/log/slog). 
Put the code in the folder `../agent-manager`.
This process should run in a loop, performing the the following actions sequentially in a loop.

1. sleep 10 seconds
2. retrieve pending tasks
3. distribute tasks to agents
4. update task status according to execution results

Each one of these actions is described in detail in the following sections.

## Sleep 10 seconds
In order to avoid busy loops, at the start of each iteration the process sleeps 10 seconds.

## Retrieve pending tasks
Pending tasks should be retrieved using the method `list-tasks/{status}` form the HTTP REST API described
in [002_task-api.md](./002_task-api). The `status` parameter should be set equal to `PENDING`.
The Agent Manager process should receive responses like the one below.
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

The pending tasks are in the `item` array of this JSON response body.

## Distribute tasks to agents
Two channels should be predefined. One for collecting the task ids of sucessfully completed tasks (`okChan`), and
another for collecting the ids of failed tasks (`failChan`).

For each retrived pending task do the following.
Create a concurrent child process. This child process should create 
uniquely named folder at the path `../tasks-workspace`, and run the following bash command
inside the newly create folder.
```bash
claude -p "task_description"
```

where `task_description` is the explanation of what the agent should do to fulfill the task. 
In the provided example it corresponds to "write a python function that prints 'hello world' to standard output".
Each child process can take at maximum 10 minutes to complete a task. 
After that a timeout error should be returned.
At most 5 concurrent child processes can be run at the same time.
If the task is cmpleted with no errors the child process should send the task id to `okChan`.
If the task is completed with errors the child process should send the task id to `failChan`.

After the succesful creation of a child process the main process should update the status of the task.
To do that it should use the method `update-task-status` form the HTTP REST API described
in [002_task-api.md](./002_task-api).

## update task status according to execution results
In this step the process iterates over the content of `okChan` and `failChan`.
For each task id found in `okChan`, the process should update the task status to `DONE`, by using
the method `update-task-status` form the HTTP REST API described
in [002_task-api.md](./002_task-api).
For each task id found in `failChan`, the process should update the task status to `PENDING`, by using
the method `update-task-status` form the HTTP REST API described
in [002_task-api.md](./002_task-api).


