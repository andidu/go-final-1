package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var dbSchema = `CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT '',
	title VARCHAR NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	repeat VARCHAR DEFAULT NULL
	);
	CREATE INDEX scheduler_date_index ON scheduler (date);
	`

var defaultDbFileName = "scheduler.db"
var dbFileNameOverrideKey = "TODO_DBFILE"

// Connects to the db. Creates a new db file if non is present. The db closure is the responsability of the caller
func InitDb(dbFile string) (*sql.DB, error) {
	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
	}

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		fmt.Println("Unable to open DB", err)
		return nil, err
	}
	if install {
		return db, initializeDb(db)
	}
	return db, nil
}

// Initialized db, creating all required tables
func initializeDb(db *sql.DB) error {
	var _, err = db.Exec(dbSchema)
	if err != nil {
		fmt.Println("Unable to initialize DB", err)
		return err
	}
	return nil
}

// Returns either default db filename of env var if present.
func GetDbFileName() string {
	dbFileNameOverride := os.Getenv(dbFileNameOverrideKey)
	dbFileName := defaultDbFileName
	if dbFileNameOverride != "" {
		dbFileName = dbFileNameOverride
	}
	return dbFileName
}
