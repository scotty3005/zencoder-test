-- +goose Up
-- +goose StatementBegin
CREATE TABLE tasks (
    id varchar(255) PRIMARY KEY,
    reporter varchar(255),
    name varchar(255),
    description TEXT,
    status varchar(64),
    created_at TEXT,
    updated_at TEXT
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE tasks;
-- +goose StatementEnd
