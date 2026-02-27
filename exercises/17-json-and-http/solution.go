//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	Password  string    `json:"-"`
	Bio       string    `json:"bio,omitempty"`
}

func fetchTodo() {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Status:", resp.StatusCode)

	var todo struct {
		UserID    int    `json:"userId"`
		ID        int    `json:"id"`
		Title     string `json:"title"`
		Completed bool   `json:"completed"`
	}
	json.Unmarshal(body, &todo)
	fmt.Printf("Todo: %+v\n", todo)
}

func createPost() {
	post := map[string]any{
		"title":  "My Post",
		"body":   "Hello from Go!",
		"userId": 1,
	}
	jsonBody, _ := json.Marshal(post)

	resp, err := http.Post(
		"https://jsonplaceholder.typicode.com/posts",
		"application/json",
		strings.NewReader(string(jsonBody)),
	)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("Status:", resp.StatusCode)
	fmt.Println("Created:", string(body))
}

func fetchWithTimeout() {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		fmt.Println("Timeout error:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("With timeout:", string(body[:80]), "...")
}

func main() {
	// JSON Marshal
	fmt.Println("=== JSON Marshal ===")
	user := User{
		ID: 1, Name: "Alice", Email: "alice@example.com",
		CreatedAt: time.Now(), Password: "secret123",
	}
	jsonPretty, _ := json.MarshalIndent(user, "", "  ")
	fmt.Println(string(jsonPretty))

	// JSON Unmarshal
	fmt.Println("\n=== JSON Unmarshal ===")
	jsonStr := `{"id": 2, "name": "Bob", "email": "bob@example.com"}`
	var user2 User
	json.Unmarshal([]byte(jsonStr), &user2)
	fmt.Printf("Parsed: %+v\n", user2)

	// Dynamic JSON
	fmt.Println("\n=== Dynamic JSON ===")
	dynamicJSON := `{"name": "test", "count": 42, "active": true}`
	var data map[string]any
	json.Unmarshal([]byte(dynamicJSON), &data)
	fmt.Println("name:", data["name"])
	fmt.Println("count:", data["count"])

	// HTTP
	fmt.Println("\n=== HTTP GET ===")
	fetchTodo()

	fmt.Println("\n=== HTTP POST ===")
	createPost()

	fmt.Println("\n=== HTTP with Timeout ===")
	fetchWithTimeout()
}
