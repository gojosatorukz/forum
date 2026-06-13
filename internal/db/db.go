package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

func Open(dbPath string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	if _, err = conn.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return nil, err
	}

	if err = runMigrations(conn); err != nil {
		return nil, err
	}

	if err = seedCategories(conn); err != nil {
		return nil, err
	}

	return conn, nil
}

func seedCategories(conn *sql.DB) error {
	categories := []string{"General", "Tech", "Politics", "Sport", "Science", "Other"}
	for _, name := range categories {
		if _, err := conn.Exec("INSERT OR IGNORE INTO categories (name) VALUES (?)", name); err != nil {
			return err
		}
	}
	return nil
}
