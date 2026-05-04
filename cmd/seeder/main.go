package main

import (
	"bookshelf-api-go/internal/config"
	"bookshelf-api-go/internal/db"
	"log"
)

func main() {
	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Connect to DB
	dbConn, err := db.NewDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	// 3. Create Table if it doesn't exist
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS books (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		author VARCHAR(255) NOT NULL,
		isbn VARCHAR(13) UNIQUE,
		published_year INT,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = dbConn.Exec(createTableSQL)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	log.Println("Table 'books' ensured.")

	// 4. Check if books already exist
	var count int
	err = dbConn.QueryRow("SELECT COUNT(*) FROM books").Scan(&count)
	if err != nil {
		log.Fatalf("Failed to check book count: %v", err)
	}

	if count > 0 {
		log.Println("Database already has books. Skipping seed.")
		return
	}

	log.Println("Seeding database with classic African literature...")

	// 5. The Data
	books := []struct {
		Title         string
		Author        string
		ISBN          string
		PublishedYear int
	}{
		{"Things Fall Apart", "Chinua Achebe", "9780385474542", 1958},
		{"The Lion and the Jewel", "Wole Soyinka", "9780195064346", 1963},
		{"Half of a Yellow Sun", "Chimamanda Ngozi Adichie", "9781400044160", 2006},
		{"Americanah", "Chimamanda Ngozi Adichie", "9780307455925", 2013},
		{"The Joys of Motherhood", "Buchi Emecheta", "9780435905002", 1979},
		{"Season of Migration to the North", "Tayeb Salih", "9780143106258", 1966},
		{"We Need New Names", "NoViolet Bulawayo", "9780316230827", 2013},
		{"The Famished Road", "Ben Okri", "9780140149340", 1991},
		{"Coal Camp Boy", "Cyprian Ekwensi", "9780175360208", 1970},
		{"Death and the King's Horseman", "Wole Soyinka", "9780393330250", 1975},
	}

	// 6. Insert Data
	query := "INSERT INTO books (title, author, isbn, published_year) VALUES ($1, $2, $3, $4)"
	for _, b := range books {
		_, err := dbConn.Exec(query, b.Title, b.Author, b.ISBN, b.PublishedYear)
		if err != nil {
			log.Printf("Error inserting %s: %v", b.Title, err)
		} else {
			log.Printf("Inserted: %s", b.Title)
		}
	}

	log.Println("Seeding complete! 🇳🇬📚")
}
