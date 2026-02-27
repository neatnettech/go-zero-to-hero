//go:build ignore

package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}

func initDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			done BOOLEAN DEFAULT FALSE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func addTask(db *sql.DB, title string) (int64, error) {
	result, err := db.Exec("INSERT INTO tasks (title) VALUES (?)", title)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func getAllTasks(db *sql.DB) ([]Task, error) {
	rows, err := db.Query("SELECT id, title, done, created_at FROM tasks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func getTask(db *sql.DB, id int) (*Task, error) {
	var t Task
	err := db.QueryRow("SELECT id, title, done, created_at FROM tasks WHERE id = ?", id).
		Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func completeTask(db *sql.DB, id int) error {
	_, err := db.Exec("UPDATE tasks SET done = TRUE WHERE id = ?", id)
	return err
}

func deleteTask(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM tasks WHERE id = ?", id)
	return err
}

func addMultipleTasks(db *sql.DB, titles []string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("INSERT INTO tasks (title) VALUES (?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, title := range titles {
		_, err := stmt.Exec(title)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func main() {
	dbPath := "tasks.db"
	os.Remove(dbPath) // start fresh for demo

	db, err := initDB(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create
	id, _ := addTask(db, "Learn Go")
	fmt.Println("Created task with ID:", id)
	addTask(db, "Build a REST API")
	addTask(db, "Deploy to production")

	// Read all
	fmt.Println("\nAll tasks:")
	tasks, _ := getAllTasks(db)
	for _, t := range tasks {
		fmt.Printf("  [%d] %s (done: %v, created: %s)\n",
			t.ID, t.Title, t.Done, t.CreatedAt.Format("2006-01-02"))
	}

	// Read one
	task, _ := getTask(db, 1)
	fmt.Printf("\nTask 1: %+v\n", task)

	// Update
	completeTask(db, 1)
	fmt.Println("\nAfter completing task 1:")
	tasks, _ = getAllTasks(db)
	for _, t := range tasks {
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Printf("  %s %s\n", status, t.Title)
	}

	// Delete
	deleteTask(db, 3)
	fmt.Println("\nAfter deleting task 3:")
	tasks, _ = getAllTasks(db)
	for _, t := range tasks {
		fmt.Printf("  [%d] %s\n", t.ID, t.Title)
	}

	// Transaction
	addMultipleTasks(db, []string{"Write tests", "Review PR", "Merge to main"})
	fmt.Println("\nAfter transaction insert:")
	tasks, _ = getAllTasks(db)
	for _, t := range tasks {
		fmt.Printf("  [%d] %s\n", t.ID, t.Title)
	}

	os.Remove(dbPath)
}
