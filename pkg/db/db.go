package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema = `CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(256) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX IF NOT EXISTS date_index ON scheduler (date);`

func GetDB() *sql.DB {
	return db
}

func Init(dbFile string) error {

	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("DB opening err: %w", err)
	}

	if install || true {
		if _, err := db.Exec(schema); err != nil {
			return fmt.Errorf("schema creating err: %w", err)
		}
		if install {

			log.Println("table and index are created")
		}
	}

	log.Println("DB ready to work")
	return nil
}
