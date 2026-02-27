//go:build ignore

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

type Book struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Year      int       `json:"year"`
	CreatedAt time.Time `json:"created_at"`
}

type BookStore struct {
	mu     sync.RWMutex
	books  map[int]Book
	nextID int
}

func NewBookStore() *BookStore {
	return &BookStore{books: make(map[int]Book), nextID: 1}
}

func (s *BookStore) GetAll() []Book {
	s.mu.RLock()
	defer s.mu.RUnlock()
	books := make([]Book, 0, len(s.books))
	for _, b := range s.books {
		books = append(books, b)
	}
	return books
}

func (s *BookStore) GetByID(id int) (Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.books[id]
	return b, ok
}

func (s *BookStore) Create(b Book) Book {
	s.mu.Lock()
	defer s.mu.Unlock()
	b.ID = s.nextID
	b.CreatedAt = time.Now()
	s.nextID++
	s.books[b.ID] = b
	return b
}

func (s *BookStore) Update(id int, b Book) (Book, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.books[id]
	if !ok {
		return Book{}, false
	}
	b.ID = id
	b.CreatedAt = existing.CreatedAt
	s.books[id] = b
	return b, true
}

func (s *BookStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.books[id]
	if ok {
		delete(s.books, id)
	}
	return ok
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (s *BookStore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/books")
	path = strings.TrimPrefix(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, s.GetAll())

		case http.MethodPost:
			var b Book
			if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
				writeError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			if b.Title == "" {
				writeError(w, http.StatusBadRequest, "title is required")
				return
			}
			created := s.Create(b)
			writeJSON(w, http.StatusCreated, created)

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	} else {
		id, err := strconv.Atoi(path)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}

		switch r.Method {
		case http.MethodGet:
			book, ok := s.GetByID(id)
			if !ok {
				writeError(w, http.StatusNotFound, "book not found")
				return
			}
			writeJSON(w, http.StatusOK, book)

		case http.MethodPut:
			var b Book
			if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
				writeError(w, http.StatusBadRequest, "invalid JSON")
				return
			}
			updated, ok := s.Update(id, b)
			if !ok {
				writeError(w, http.StatusNotFound, "book not found")
				return
			}
			writeJSON(w, http.StatusOK, updated)

		case http.MethodDelete:
			if !s.Delete(id) {
				writeError(w, http.StatusNotFound, "book not found")
				return
			}
			w.WriteHeader(http.StatusNoContent)

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	store := NewBookStore()

	// Seed some data
	store.Create(Book{Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015})
	store.Create(Book{Title: "Concurrency in Go", Author: "Katherine Cox-Buday", Year: 2017})

	mux := http.NewServeMux()
	mux.Handle("/api/books", store)
	mux.Handle("/api/books/", store)

	handler := loggingMiddleware(mux)

	fmt.Println("Server running on http://localhost:8080")
	fmt.Println("Try:")
	fmt.Println("  curl http://localhost:8080/api/books")
	fmt.Println("  curl http://localhost:8080/api/books/1")
	fmt.Println(`  curl -X POST http://localhost:8080/api/books -d '{"title":"New Book","author":"You","year":2024}'`)
	fmt.Println(`  curl -X PUT http://localhost:8080/api/books/1 -d '{"title":"Updated","author":"You","year":2024}'`)
	fmt.Println("  curl -X DELETE http://localhost:8080/api/books/1")

	log.Fatal(http.ListenAndServe(":8080", handler))
}
