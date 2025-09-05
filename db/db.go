package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./comments.db")
	if err != nil {
		return nil, err
	}
	createTableQuery := `
	CREATE TABLE IF NOT EXISTS comments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		parent_id INTEGER,
		author TEXT NOT NULL,
		text TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (parent_id) REFERENCES comments (id) ON DELETE CASCADE
	);`

	_, err = db.Exec(createTableQuery)
	if err != nil {
		return nil, err
	}
	createIndexQuery := `CREATE INDEX IF NOT EXISTS idx_comments_text ON comments(text);`
	_, err = db.Exec(createIndexQuery)
	if err != nil {
		return nil, err
	}
	return db, nil
}
