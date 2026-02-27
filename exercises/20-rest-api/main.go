// Exercise 20: REST API (Capstone Project)
//
// Learn: HTTP server, routing, middleware, JSON APIs, full CRUD
//
// This is the capstone — build a complete REST API using only the standard library.
// This is exactly the kind of project that impresses in Go interviews.
//
// API endpoints:
//   GET    /api/books        — List all books
//   GET    /api/books/{id}   — Get a single book
//   POST   /api/books        — Create a book
//   PUT    /api/books/{id}   — Update a book
//   DELETE /api/books/{id}   — Delete a book
//
// Run: go run main.go
// Test: curl http://localhost:8080/api/books

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// TODO 1: Define the Book model
// type Book struct {
//     ID        int       `json:"id"`
//     Title     string    `json:"title"`
//     Author    string    `json:"author"`
//     Year      int       `json:"year"`
//     CreatedAt time.Time `json:"created_at"`
// }

// TODO 2: Create an in-memory store (thread-safe with mutex)
// type BookStore struct {
//     mu     sync.RWMutex
//     books  map[int]Book
//     nextID int
// }
//
// func NewBookStore() *BookStore {
//     return &BookStore{books: make(map[int]Book), nextID: 1}
// }

// TODO 3: Implement CRUD methods on BookStore
// func (s *BookStore) GetAll() []Book { ... }
// func (s *BookStore) GetByID(id int) (Book, bool) { ... }
// func (s *BookStore) Create(b Book) Book { ... }
// func (s *BookStore) Update(id int, b Book) (Book, bool) { ... }
// func (s *BookStore) Delete(id int) bool { ... }

// TODO 4: Write a JSON response helper
// func writeJSON(w http.ResponseWriter, status int, data any) {
//     w.Header().Set("Content-Type", "application/json")
//     w.WriteHeader(status)
//     json.NewEncoder(w).Encode(data)
// }

// TODO 5: Write error response helper
// func writeError(w http.ResponseWriter, status int, message string) {
//     writeJSON(w, status, map[string]string{"error": message})
// }

// TODO 6: Implement the handler
// func (s *BookStore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
//     // Route: /api/books or /api/books/{id}
//     path := strings.TrimPrefix(r.URL.Path, "/api/books")
//     path = strings.TrimPrefix(path, "/")
//
//     if path == "" {
//         switch r.Method {
//         case http.MethodGet:    // list all
//         case http.MethodPost:   // create
//         default:
//             writeError(w, http.StatusMethodNotAllowed, "method not allowed")
//         }
//     } else {
//         id, err := strconv.Atoi(path)
//         if err != nil { writeError(w, 400, "invalid id"); return }
//         switch r.Method {
//         case http.MethodGet:    // get by id
//         case http.MethodPut:    // update
//         case http.MethodDelete: // delete
//         default:
//             writeError(w, http.StatusMethodNotAllowed, "method not allowed")
//         }
//     }
// }

// TODO 7: Write logging middleware
// func loggingMiddleware(next http.Handler) http.Handler {
//     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//         start := time.Now()
//         next.ServeHTTP(w, r)
//         log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
//     })
// }

func main() {
	fmt.Println("Build the REST API, then run it!")
	fmt.Println("Test with:")
	fmt.Println("  curl http://localhost:8080/api/books")
	fmt.Println(`  curl -X POST http://localhost:8080/api/books -d '{"title":"The Go Programming Language","author":"Donovan & Kernighan","year":2015}'`)
	fmt.Println("  curl http://localhost:8080/api/books/1")

	// store := NewBookStore()
	//
	// mux := http.NewServeMux()
	// mux.Handle("/api/books", store)
	// mux.Handle("/api/books/", store)
	//
	// handler := loggingMiddleware(mux)
	//
	// fmt.Println("Server running on :8080")
	// log.Fatal(http.ListenAndServe(":8080", handler))

	_ = json.NewEncoder
	_ = log.Fatal
	_ = strconv.Atoi
	_ = strings.TrimPrefix
	_ = sync.RWMutex{}
	_ = time.Now
	_ = http.ListenAndServe
}
