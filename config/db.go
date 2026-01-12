package config

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	connStr := "host=localhost port=5432 user=postgres password=Karthik_19 dbname=postgres sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error opening database:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Error connecting to database:", err)
	}

	DB = db
	log.Println("PostgreSQL connected")
}
