package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"

	"github.com/JorgeFi18/books-api-go/internal/service"
	"github.com/JorgeFi18/books-api-go/internal/store"
	"github.com/JorgeFi18/books-api-go/internal/transport"
)

func main() {
	// Connect to SQLite
	db, err := sql.Open("sqlite3", "./books.db")

	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	// Create table if not exists
	q := `
		CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			author TEXT NOT NULL
		)
	`

	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}

	// Use dependencies
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	// Setup router
	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookByID)

	// Start and listen server
	fmt.Println("🚀 Server listen in http://localhost:8080")
	fmt.Println("📚 API Endpoints:")
	fmt.Println("	GET	/books - Get all books")
	fmt.Println("	POST /books - Create a new book")
	fmt.Println("	PUT	/books/{id} - Update a book")
	fmt.Println("	DELETE /books/{id} - Delete a book")
	fmt.Println("	GET /books/{id} - Get a book")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
