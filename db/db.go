package db

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

type Database struct {
	db *sql.DB
}

func InitDB(config *Config) (*Database, error) {
	if config == nil || config.Path == "" {
		return nil, errors.New("database.path is required")
	}
	path, err := filepath.Abs(config.Path)
	if err != nil {
		return nil, err
	}
	// Create new databases with private permissions before SQLite opens them.
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}

	// Apply connection-local pragmas even when database/sql reconnects.
	dsn := url.URL{
		Scheme: "file",
		Path:   filepath.ToSlash(path),
		RawQuery: "_pragma=foreign_keys(1)" +
			"&_pragma=busy_timeout(5000)" +
			"&_pragma=journal_mode(WAL)",
	}
	conn, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec(schema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("initialize SQLite database: %w", err)
	}
	return &Database{db: conn}, nil
}

func (db *Database) Close() error {
	return db.db.Close()
}
