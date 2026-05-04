package main

import (
	"bookshelf-api-go/internal/config"
	"bookshelf-api-go/internal/db"
	"bookshelf-api-go/internal/handlers"
	"log"
	"net/http"
)

func main() {
	// 1. Load Configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Connect to Database
	dbConn, err := db.NewDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	// 3. Initialize Handlers
	h := handlers.NewHandler(dbConn)

	// 4. Setup Router (Standard Library)
	mux := http.NewServeMux()

	// Define Routes
	mux.HandleFunc("/books", h.HandleBooks)     // Handles /books
	mux.HandleFunc("/books/", h.HandleBookByID) // Handles /books/1, /books/2, etc.

	// 5. Start Server
	addr := ":" + cfg.AppPort
	log.Printf("Server starting on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
