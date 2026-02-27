// Exercise 18: Database (SQLite)
//
// Learn: database/sql, CRUD operations, prepared statements, transactions
//
// database/sql is Go's standard database interface. It works with any SQL
// database through drivers. We'll use SQLite (no server needed).
//
// Run: go get modernc.org/sqlite
//      go run main.go

package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite" // SQLite driver — the _ import registers the driver
)

// TODO 1: Define a Task struct
// type Task struct {
//     ID        int
//     Title     string
//     Done      bool
//     CreatedAt time.Time
// }

// TODO 2: Create the database and table
// func initDB(dbPath string) (*sql.DB, error) {
//     db, err := sql.Open("sqlite", dbPath)
//     if err != nil { return nil, err }
//
//     _, err = db.Exec(`
//         CREATE TABLE IF NOT EXISTS tasks (
//             id INTEGER PRIMARY KEY AUTOINCREMENT,
//             title TEXT NOT NULL,
//             done BOOLEAN DEFAULT FALSE,
//             created_at DATETIME DEFAULT CURRENT_TIMESTAMP
//         )
//     `)
//     if err != nil { return nil, err }
//     return db, nil
// }

// TODO 3: Insert a task (CREATE)
// func addTask(db *sql.DB, title string) (int64, error) {
//     result, err := db.Exec("INSERT INTO tasks (title) VALUES (?)", title)
//     if err != nil { return 0, err }
//     return result.LastInsertId()
// }

// TODO 4: Get all tasks (READ)
// func getAllTasks(db *sql.DB) ([]Task, error) {
//     rows, err := db.Query("SELECT id, title, done, created_at FROM tasks")
//     if err != nil { return nil, err }
//     defer rows.Close()
//
//     var tasks []Task
//     for rows.Next() {
//         var t Task
//         err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
//         if err != nil { return nil, err }
//         tasks = append(tasks, t)
//     }
//     return tasks, rows.Err()
// }

// TODO 5: Get a single task by ID
// func getTask(db *sql.DB, id int) (*Task, error) {
//     var t Task
//     err := db.QueryRow("SELECT id, title, done, created_at FROM tasks WHERE id = ?", id).
//         Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
//     if err == sql.ErrNoRows { return nil, nil }
//     if err != nil { return nil, err }
//     return &t, nil
// }

// TODO 6: Update a task (UPDATE)
// func completeTask(db *sql.DB, id int) error {
//     _, err := db.Exec("UPDATE tasks SET done = TRUE WHERE id = ?", id)
//     return err
// }

// TODO 7: Delete a task (DELETE)
// func deleteTask(db *sql.DB, id int) error {
//     _, err := db.Exec("DELETE FROM tasks WHERE id = ?", id)
//     return err
// }

// CHALLENGE: TODO 8 — Use a transaction
// func addMultipleTasks(db *sql.DB, titles []string) error {
//     tx, err := db.Begin()
//     if err != nil { return err }
//     defer tx.Rollback() // rollback if not committed
//
//     stmt, err := tx.Prepare("INSERT INTO tasks (title) VALUES (?)")
//     if err != nil { return err }
//     defer stmt.Close()
//
//     for _, title := range titles {
//         _, err := stmt.Exec(title)
//         if err != nil { return err }
//     }
//     return tx.Commit()
// }

func main() {
	fmt.Println("Implement the database functions above!")
	fmt.Println("Don't forget to run: go get modernc.org/sqlite")

	// db, err := initDB("tasks.db")
	// if err != nil { log.Fatal(err) }
	// defer db.Close()

	// id, _ := addTask(db, "Learn Go")
	// fmt.Println("Created task with ID:", id)

	// addTask(db, "Build a REST API")
	// addTask(db, "Deploy to production")

	// tasks, _ := getAllTasks(db)
	// for _, t := range tasks {
	//     fmt.Printf("[%d] %s (done: %v)\n", t.ID, t.Title, t.Done)
	// }

	// completeTask(db, 1)
	// deleteTask(db, 3)

	_ = sql.Open
	_ = log.Fatal
	_ = time.Now
}
