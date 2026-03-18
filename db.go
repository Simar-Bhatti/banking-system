package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var db *sql.DB

func initDB() {
	connStr := "host=localhost port=5432 user=postgres password=postgres123 dbname=gobank sslmode=disable"

	var err error
	db, err = sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal("Failed to Connect to Database: ", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Database unreachable: ", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id       INTEGER PRIMARY KEY,
			username TEXT    UNIQUE NOT NULL,
			password TEXT    NOT NULL,
			balance  INTEGER NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}

	fmt.Println("Connected to database.")
}
