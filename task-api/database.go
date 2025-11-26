package main

import (
	"database/sql"
	"log/slog"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes and returns a database connection
func InitDB(dbPath string) (*sql.DB, error) {
	slog.Info("Initializing database connection", "path", dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		slog.Error("Failed to open database", "error", err)
		return nil, err
	}

	// Test the connection
	if err = db.Ping(); err != nil {
		slog.Error("Failed to ping database", "error", err)
		return nil, err
	}

	slog.Info("Database connection established successfully")
	return db, nil
}
