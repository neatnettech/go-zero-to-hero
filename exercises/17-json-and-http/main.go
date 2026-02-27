// Exercise 17: JSON and HTTP
//
// Learn: encoding/json, struct tags, net/http client, building an API client
//
// JSON and HTTP are essential for any backend developer.
// Go's standard library handles both without external dependencies.

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// === JSON STRUCT TAGS ===

// TODO 1: Define a struct with JSON tags
// Tags control how fields are marshaled/unmarshaled.
// type User struct {
//     ID        int       `json:"id"`
//     Name      string    `json:"name"`
//     Email     string    `json:"email"`
//     CreatedAt time.Time `json:"created_at"`
//     Password  string    `json:"-"`          // "-" means NEVER include in JSON
//     Bio       string    `json:"bio,omitempty"` // omitempty skips zero values
// }

// === JSON MARSHAL (struct → JSON) ===

// TODO 2: Marshal a struct to JSON
// user := User{
//     ID: 1, Name: "Alice", Email: "alice@example.com",
//     CreatedAt: time.Now(), Password: "secret123",
// }
// jsonBytes, err := json.Marshal(user)
// fmt.Println(string(jsonBytes))  // Password won't appear!
//
// Pretty print:
// jsonPretty, _ := json.MarshalIndent(user, "", "  ")
// fmt.Println(string(jsonPretty))

// === JSON UNMARSHAL (JSON → struct) ===

// TODO 3: Unmarshal JSON into a struct
// jsonStr := `{"id": 2, "name": "Bob", "email": "bob@example.com"}`
// var user2 User
// err := json.Unmarshal([]byte(jsonStr), &user2)
// fmt.Printf("Parsed: %+v\n", user2)

// === JSON WITH MAPS (dynamic JSON) ===

// TODO 4: Unmarshal unknown JSON into map[string]any
// dynamicJSON := `{"name": "test", "count": 42, "active": true}`
// var data map[string]any
// json.Unmarshal([]byte(dynamicJSON), &data)
// fmt.Println(data["name"])  // type assertion needed for specific types

// === HTTP CLIENT ===

// TODO 5: Make a GET request
// func fetchTodo() {
//     resp, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
//     if err != nil {
//         fmt.Println("Error:", err)
//         return
//     }
//     defer resp.Body.Close()  // ALWAYS close the body!
//
//     body, _ := io.ReadAll(resp.Body)
//     fmt.Println("Status:", resp.StatusCode)
//     fmt.Println("Body:", string(body))
//
//     // Unmarshal directly from response
//     var todo struct {
//         UserID    int    `json:"userId"`
//         ID        int    `json:"id"`
//         Title     string `json:"title"`
//         Completed bool   `json:"completed"`
//     }
//     json.Unmarshal(body, &todo)
//     fmt.Printf("Todo: %+v\n", todo)
// }

// TODO 6: Make a POST request with JSON body
// func createPost() {
//     post := map[string]any{
//         "title":  "My Post",
//         "body":   "Hello from Go!",
//         "userId": 1,
//     }
//     jsonBody, _ := json.Marshal(post)
//
//     resp, err := http.Post(
//         "https://jsonplaceholder.typicode.com/posts",
//         "application/json",
//         strings.NewReader(string(jsonBody)),
//     )
//     if err != nil { ... }
//     defer resp.Body.Close()
//
//     body, _ := io.ReadAll(resp.Body)
//     fmt.Println("Created:", string(body))
// }

// TODO 7: Use http.Client with timeout (production best practice)
// func fetchWithTimeout() {
//     client := &http.Client{Timeout: 5 * time.Second}
//     resp, err := client.Get("https://jsonplaceholder.typicode.com/posts/1")
//     ...
// }

func main() {
	// Uncomment and implement the TODOs above, then test here.
	fmt.Println("Implement the JSON and HTTP exercises above!")

	_ = json.Marshal
	_ = io.ReadAll
	_ = http.Get
	_ = strings.NewReader
	_ = time.Second
}
