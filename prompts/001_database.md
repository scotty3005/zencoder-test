# Backend database for the API for submitting aget tasks

Use [goose](https://github.com/pressly/goose) to create the migration SQL queries necessary for povisioning 
an SQLite databse with the folling tables.

Create a bash script for running the migrations.
The databse file path should be `./database.sqlite`.

## Table `tasks`
Table `tasks` stores all the meta-data relative to tasks created by the users.

It has the following columns.
* `id`: unique identifier of a task.
* `reporter`: the creator of the task. 
* `name`: the name or title of the task.
* `description`: the explanation of what should be done to perform correctly the task.
* `status`: an indicator of the current status of a task (e.g. "PENDING", "IN_PROGRESS", "DONE").
* `created_at`: timestamp indicating the task creation time.
* `updated_at`: timestamp indicating the last task update time. 

It can be initialized according to the following query.
```sqlite
CREATE TABLE tasks
(id varchar(255) PRIMARY KEY,
 reporter varchar(255),
 name varchar(255),
 description TEXT,
 status varchar(64),
 created_at TEXT,
 updated_at TEXT)
```
