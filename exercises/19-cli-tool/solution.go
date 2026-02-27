//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

const dataFile = "todos.json"

func loadTasks() ([]Task, error) {
	data, err := os.ReadFile(dataFile)
	if os.IsNotExist(err) {
		return []Task{}, nil
	}
	if err != nil {
		return nil, err
	}
	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	return tasks, err
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func nextID(tasks []Task) int {
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}

func addTask(title string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	task := Task{
		ID:        nextID(tasks),
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}
	tasks = append(tasks, task)
	if err := saveTasks(tasks); err != nil {
		return err
	}
	fmt.Printf("Added task #%d: %s\n", task.ID, task.Title)
	return nil
}

func listTasks() error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		fmt.Println("No tasks yet! Add one with: todo add <title>")
		return nil
	}
	for _, t := range tasks {
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Printf("%s #%d: %s (created %s)\n",
			status, t.ID, t.Title, t.CreatedAt.Format("Jan 2"))
	}
	return nil
}

func markDone(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Done = true
			if err := saveTasks(tasks); err != nil {
				return err
			}
			fmt.Printf("Marked task #%d as done: %s\n", id, t.Title)
			return nil
		}
	}
	return fmt.Errorf("task #%d not found", id)
}

func deleteTask(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			if err := saveTasks(tasks); err != nil {
				return err
			}
			fmt.Printf("Deleted task #%d: %s\n", id, t.Title)
			return nil
		}
	}
	return fmt.Errorf("task #%d not found", id)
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

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo add <title>")
			os.Exit(1)
		}
		err = addTask(os.Args[2])
	case "list":
		err = listTasks()
	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo done <id>")
			os.Exit(1)
		}
		id, parseErr := strconv.Atoi(os.Args[2])
		if parseErr != nil {
			fmt.Println("Invalid ID:", os.Args[2])
			os.Exit(1)
		}
		err = markDone(id)
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: todo delete <id>")
			os.Exit(1)
		}
		id, parseErr := strconv.Atoi(os.Args[2])
		if parseErr != nil {
			fmt.Println("Invalid ID:", os.Args[2])
			os.Exit(1)
		}
		err = deleteTask(id)
	default:
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
