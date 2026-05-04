package handlers

import (
	"bookshelf-api-go/internal/utils"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Book struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	Author        string    `json:"author"`
	ISBN          string    `json:"isbn,omitempty"`
	PublishedYear int       `json:"published_year,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	TimeAgo       string    `json:"time_ago"`
	RichTimeAgo   string    `json:"rich_time_ago"`
}

type Handler struct {
	DB *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{DB: db}
}

// HandleBooks routes GET and POST requests for /books
func (h *Handler) HandleBooks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetBooks(w, r)
	case http.MethodPost:
		h.CreateBook(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleBookByID handles GET, PUT, DELETE for /books/{id}
func (h *Handler) HandleBookByID(w http.ResponseWriter, r *http.Request) {
	// 1. Extract ID
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid Book ID", http.StatusBadRequest)
		return
	}

	// 2. Route based on Method
	switch r.Method {
	case http.MethodGet:
		h.GetBookByID(w, r, id)
	case http.MethodPut:
		h.UpdateBook(w, r, id)
	case http.MethodDelete:
		h.DeleteBook(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// GetBookByID fetches a single book
func (h *Handler) GetBookByID(w http.ResponseWriter, r *http.Request, id int) {
	var b Book
	query := "SELECT id, title, author, isbn, published_year, created_at FROM books WHERE id = $1"
	err := h.DB.QueryRow(query, id).Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.PublishedYear, &b.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Book not found", http.StatusNotFound)
			return
		}
		log.Printf("Error fetching book: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	b.TimeAgo = utils.FormatTimeAgo(b.CreatedAt)
	b.RichTimeAgo = utils.FormatDurationComprehensive(b.CreatedAt)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(b)
}

// UpdateBook updates an existing book
func (h *Handler) UpdateBook(w http.ResponseWriter, r *http.Request, id int) {
	var b Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// We only update title, author, isbn, and year. We don't change ID or CreatedAt.
	query := "UPDATE books SET title = $1, author = $2, isbn = $3, published_year = $4 WHERE id = $5 RETURNING id, created_at"
	err := h.DB.QueryRow(query, b.Title, b.Author, b.ISBN, b.PublishedYear, id).Scan(&b.ID, &b.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Book not found", http.StatusNotFound)
			return
		}
		log.Printf("Error updating book: %v", err)
		http.Error(w, "Failed to update book", http.StatusInternalServerError)
		return
	}

	b.TimeAgo = utils.FormatTimeAgo(b.CreatedAt)
	b.RichTimeAgo = utils.FormatDurationComprehensive(b.CreatedAt)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(b)
}

// DeleteBook removes a book
func (h *Handler) DeleteBook(w http.ResponseWriter, r *http.Request, id int) {
	query := "DELETE FROM books WHERE id = $1"
	res, err := h.DB.Exec(query, id)
	if err != nil {
		log.Printf("Error deleting book: %v", err)
		http.Error(w, "Failed to delete book", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent) // 204 No Content is standard for successful DELETE
}

// GetBooks fetches books with Pagination and Search
func (h *Handler) GetBooks(w http.ResponseWriter, r *http.Request) {
	// 1. Parse Query Parameters
	query := r.URL.Query()

	// Pagination defaults
	pageStr := query.Get("page")
	limitStr := query.Get("limit")
	searchTerm := query.Get("search")

	page := 1
	limit := 10 // Default limit

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	// Calculate OFFSET for SQL
	offset := (page - 1) * limit

	// 2. Build the SQL Query dynamically
	var rows *sql.Rows
	var err error

	if searchTerm != "" {
		// Search by Title or Author (Case-insensitive using ILIKE for Postgres)
		sqlQuery := "SELECT id, title, author, isbn, published_year, created_at FROM books WHERE title ILIKE $1 OR author ILIKE $1 ORDER BY id DESC LIMIT $2 OFFSET $3"
		rows, err = h.DB.Query(sqlQuery, "%"+searchTerm+"%", limit, offset)
	} else {
		// Standard Paginated Query
		sqlQuery := "SELECT id, title, author, isbn, published_year, created_at FROM books ORDER BY id DESC LIMIT $1 OFFSET $2"
		rows, err = h.DB.Query(sqlQuery, limit, offset)
	}

	if err != nil {
		log.Printf("DB Query Error: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": "Database unavailable"})
		return
	}
	defer rows.Close()

	// 3. Process Results
	var books []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.PublishedYear, &b.CreatedAt); err != nil {
			log.Printf("Scan Error: %v", err)
			continue
		}
		b.TimeAgo = utils.FormatTimeAgo(b.CreatedAt)
		b.RichTimeAgo = utils.FormatDurationComprehensive(b.CreatedAt)
		books = append(books, b)
	}

	// 4. Return JSON with Metadata
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   books,
		"pagination": map[string]int{
			"current_page": page,
			"limit":        limit,
			"total_items":  len(books), // Note: For real total count, we'd need a separate COUNT(*) query
		},
	})
}

// GetBooks fetches all books
// func (h *Handler) GetBooks(w http.ResponseWriter, r *http.Request) {
// 	rows, err := h.DB.Query("SELECT id, title, author, isbn, published_year, created_at FROM books")
// 	if err != nil {
// 		log.Printf("DB Connection Error: %v", err)
// 		w.Header().Set("Content-Type", "application/json")
// 		w.WriteHeader(http.StatusInternalServerError)
// 		json.NewEncoder(w).Encode(map[string]string{"status": "error", "message": "Database unavailable"})
// 		return
// 	}
// 	defer rows.Close()

// 	var books []Book
// 	for rows.Next() {
// 		var b Book
// 		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.ISBN, &b.PublishedYear, &b.CreatedAt); err != nil {
// 			log.Printf("Scan Error: %v", err)
// 			continue
// 		}
// 		b.TimeAgo = utils.FormatTimeAgo(b.CreatedAt)
// 		b.RichTimeAgo = utils.FormatDurationComprehensive(b.CreatedAt)
// 		books = append(books, b)
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(books)
// }

// CreateBook adds a new book
func (h *Handler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var b Book
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	query := "INSERT INTO books (title, author, isbn, published_year) VALUES ($1, $2, $3, $4) RETURNING id, created_at"
	err := h.DB.QueryRow(query, b.Title, b.Author, b.ISBN, b.PublishedYear).Scan(&b.ID, &b.CreatedAt)
	if err != nil {
		log.Printf("Error creating book: %v", err)
		http.Error(w, "Failed to create book", http.StatusInternalServerError)
		return
	}

	b.TimeAgo = utils.FormatTimeAgo(b.CreatedAt)
	b.RichTimeAgo = utils.FormatDurationComprehensive(b.CreatedAt)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(b)
}
