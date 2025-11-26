Agent examples

Create an example of agent task submissions.
These example should be a Python script submitting 10 requests to the API described in [./002_task-api.md](./002_task-api.md).
The requests should be sent cuncurrently.
Each request should submit a task requesting the implementation of a python function the prints "Hello world" in a different language 
(e.g. English, Spanish, Italian, ...).
The script should store the task IDs retuned by the API and check every 3 seconds the status of submitted tasks, unsing the method `get-task`.
The script can end sucessfully only if all submitted tasks have status `DONE`.
If after 10 minutes not all tasks have status `DONE` the script exits with an error.
Implement extensive logging within the script unsing the Pytinh logging package 
(see [documentation](https://docs.python.org/3/library/logging.html)).
Make the script executable from termminal.
Create a `requirement.txt` for specifying eventual dependencies.
Create a bash script that creates a virtual environment , installs the dependencies, and runs the script.
Put the code in the folder `../examples`.
