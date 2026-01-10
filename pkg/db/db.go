package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(256) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX date_index ON scheduler (date);`

func GetDB() *sql.DB {
	return db
}

func Init(dbFile string) error {
	var install bool

	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		log.Println("DB file not found, will create schema")
		install = true
	}

	var err error

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("DB opening err: %w", err)
	}

	if install {
		if _, err := db.Exec(schema); err != nil {
			return fmt.Errorf("schema creating err: %w", err)
		}
		log.Println("table and index are created")
	}

	log.Println("DB ready to work")
	return nil
}
