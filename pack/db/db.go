package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const shema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT '',
	title VARCHAR(255) NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	repeat VARCHAR(128) NOT NULL DEFAULT ''
	);
CREATE INDEX IF NOT EXISTS idx_date ON scheduler(date);
`

func Init(dbFile string) error {
	install := false

	_, err := os.Stat(dbFile)
	if err != nil {
		install = true
	}

	cr, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("cant open db: %w", err)
	}

	if install {
		_, err = cr.Exec(shema)
		if err != nil {
			return fmt.Errorf("cant open do shema: %w", err)
		}
	}

	db = cr
	return nil
}

func CloseDB() error {
	if db != nil {
		err := db.Close()
		db = nil
		return err
	}
	return nil
}
