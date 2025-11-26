#!/bin/bash

# Database file path
DB_PATH="./database.sqlite"

# Migrations directory
MIGRATIONS_DIR="./migrations"

# Check if goose is installed
if ! command -v goose &> /dev/null; then
    echo "Error: goose is not installed"
    echo "Install it with: go install github.com/pressly/goose/v3/cmd/goose@latest"
    exit 1
fi

# Run migrations
echo "Running migrations..."
goose -dir "$MIGRATIONS_DIR" sqlite3 "$DB_PATH" up

if [ $? -eq 0 ]; then
    echo "Migrations completed successfully!"
else
    echo "Migration failed!"
    exit 1
fi
