package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"

	"github.com/Raghavendra-S-I/Goose_Migration/internal/api"
	"github.com/Raghavendra-S-I/Goose_Migration/internal/db"
)

func main() {

	// load .env
	godotenv.Load()

	database, err := db.Connect()
	if err != nil {
		log.Fatal("DB connect error:", err)
	}

	// run migrations
	if err := goose.Up(database, "./migrations"); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// API setup
	api := api.New(database)
	api.Routes()

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
