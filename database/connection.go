package database

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"log"
)

var DB *sql.DB

func Connect() {
	var err error
	DB, err = sql.Open("sqlite3", "/Users/emir-/Documents/higher-lower/database/singers.db")
	if err != nil {
		log.Fatal(err)
	}
}

func Close() {
	err := DB.Close()
	if err != nil {
		log.Fatal(err)
	}
}
