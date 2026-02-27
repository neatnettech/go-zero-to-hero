// Exercise 19: CLI Tool
//
// Learn: os.Args, flag package, subcommands, stdin/stdout
//
// Build a "todo" CLI tool from scratch using only the standard library.
// This is a practical exercise — you'll build something actually useful!
//
// Usage:
//   go run main.go add "Buy groceries"
//   go run main.go list
//   go run main.go done 1
//   go run main.go delete 1

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

// TODO 1: Define the Task and TaskList types
// type Task struct {
//     ID        int       `json:"id"`
//     Title     string    `json:"title"`
//     Done      bool      `json:"done"`
//     CreatedAt time.Time `json:"created_at"`
// }

const dataFile = "todos.json"

// TODO 2: Load tasks from a JSON file
// func loadTasks() ([]Task, error) {
//     data, err := os.ReadFile(dataFile)
//     if os.IsNotExist(err) {
//         return []Task{}, nil
//     }
//     if err != nil { return nil, err }
//     var tasks []Task
//     err = json.Unmarshal(data, &tasks)
//     return tasks, err
// }

// TODO 3: Save tasks to a JSON file
// func saveTasks(tasks []Task) error {
//     data, err := json.MarshalIndent(tasks, "", "  ")
//     if err != nil { return err }
//     return os.WriteFile(dataFile, data, 0644)
// }

// TODO 4: Get the next available ID
// func nextID(tasks []Task) int {
//     maxID := 0
//     for _, t := range tasks {
//         if t.ID > maxID { maxID = t.ID }
//     }
//     return maxID + 1
// }

// TODO 5: Implement subcommands
// func addTask(title string) error { ... }
// func listTasks() error { ... }
// func markDone(id int) error { ... }
// func deleteTask(id int) error { ... }

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// TODO 6: Route subcommands
	// switch os.Args[1] {
	// case "add":
	//     if len(os.Args) < 3 {
	//         fmt.Println("Usage: todo add <title>")
	//         os.Exit(1)
	//     }
	//     if err := addTask(os.Args[2]); err != nil {
	//         fmt.Println("Error:", err)
	//         os.Exit(1)
	//     }
	// case "list":
	//     if err := listTasks(); err != nil {
	//         fmt.Println("Error:", err)
	//         os.Exit(1)
	//     }
	// case "done":
	//     if len(os.Args) < 3 {
	//         fmt.Println("Usage: todo done <id>")
	//         os.Exit(1)
	//     }
	//     id, err := strconv.Atoi(os.Args[2])
	//     if err != nil {
	//         fmt.Println("Invalid ID:", os.Args[2])
	//         os.Exit(1)
	//     }
	//     if err := markDone(id); err != nil {
	//         fmt.Println("Error:", err)
	//         os.Exit(1)
	//     }
	// case "delete":
	//     similar to "done"...
	// default:
	//     printUsage()
	//     os.Exit(1)
	// }

	fmt.Println("Implement the CLI tool! Start by uncommenting the TODOs.")

	_ = json.Marshal
	_ = strconv.Atoi
	_ = time.Now
}

func printUsage() {
	fmt.Println("Usage: todo <command> [args]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  add <title>    Add a new task")
	fmt.Println("  list           List all tasks")
	fmt.Println("  done <id>      Mark a task as done")
	fmt.Println("  delete <id>    Delete a task")
}
