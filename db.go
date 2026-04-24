package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

var db *pgx.Conn

func initDB() {
	var err error

	connStr := os.Getenv("DATABASE_URL")

	db, err = pgx.Connect(context.Background(), connStr)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}
}

func createTables() {
	_, err := db.Exec(context.Background(), `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email TEXT UNIQUE,
		password TEXT
	);
	`)
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(context.Background(), `
	CREATE TABLE IF NOT EXISTS trades (
		id SERIAL PRIMARY KEY,
		user_id INTEGER,
		symbol TEXT,
		buy_price DOUBLE PRECISION,
		sell_price DOUBLE PRECISION,
		quantity DOUBLE PRECISION
	);
	`)
	if err != nil {
		log.Fatal(err)
	}
}