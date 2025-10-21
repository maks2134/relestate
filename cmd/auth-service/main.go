package main

import (
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"realestate/internal/auth"
	"realestate/pkg/db"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		user := os.Getenv("POSTGRES_USER")
		pass := os.Getenv("POSTGRES_PASSWORD")
		host := os.Getenv("POSTGRES_HOST")
		port := os.Getenv("POSTGRES_PORT")
		dbname := os.Getenv("POSTGRES_DB")
		dsn = "postgres://" + user + ":" + pass + "@" + host + ":" + port + "/" + dbname + "?sslmode=disable"
	}

	sqlxDB, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalf("failed connect db: %v", err)
	}
	if err := sqlxDB.Ping(); err != nil {
		log.Fatalf("db ping: %v", err)
	}

	store := db.NewSQLX(sqlxDB)
	authSvc := auth.NewService(store, os.Getenv("JWT_SECRET"))

	if err := auth.RunHTTPServer(authSvc); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
