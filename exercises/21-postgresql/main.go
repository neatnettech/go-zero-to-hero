//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Exercise 21: PostgreSQL with Go
//
// Prerequisites: Run `docker compose up -d` from the repo root to start PostgreSQL.
//
// Learn how to:
// 1. Connect to PostgreSQL using pgx (the most popular Go Postgres driver)
// 2. Use connection pooling with pgxpool
// 3. Perform CRUD operations with parameterized queries
// 4. Use transactions
// 5. Handle NULL values and timestamps
//
// TODO: Implement each function below. The main() function will test your implementations.

type User struct {
	ID        int
	Name      string
	Email     string
	CreatedAt time.Time
}

// TODO 1: Create a connection pool to PostgreSQL.
// Use pgxpool.New() with the DATABASE_URL environment variable.
// Default: "postgres://postgres:postgres@localhost:5432/goexercises?sslmode=disable"
func connectDB(ctx context.Context) (*pgxpool.Pool, error) {
	// YOUR CODE HERE
	return nil, fmt.Errorf("not implemented")
}

// TODO 2: Create the users table if it doesn't exist.
// Columns: id (SERIAL PRIMARY KEY), name (TEXT NOT NULL), email (TEXT UNIQUE NOT NULL),
//          created_at (TIMESTAMPTZ DEFAULT NOW())
func createTable(ctx context.Context, pool *pgxpool.Pool) error {
	// YOUR CODE HERE
	return fmt.Errorf("not implemented")
}

// TODO 3: Insert a user and return the generated ID.
// Use QueryRow with RETURNING id to get the auto-generated ID.
func insertUser(ctx context.Context, pool *pgxpool.Pool, name, email string) (int, error) {
	// YOUR CODE HERE
	return 0, fmt.Errorf("not implemented")
}

// TODO 4: Get a user by ID.
// Return nil (not an error) if the user doesn't exist.
func getUserByID(ctx context.Context, pool *pgxpool.Pool, id int) (*User, error) {
	// YOUR CODE HERE
	return nil, fmt.Errorf("not implemented")
}

// TODO 5: Get all users, ordered by created_at DESC.
func getAllUsers(ctx context.Context, pool *pgxpool.Pool) ([]User, error) {
	// YOUR CODE HERE
	return nil, fmt.Errorf("not implemented")
}

// TODO 6: Update a user's name by ID. Return the number of rows affected.
func updateUserName(ctx context.Context, pool *pgxpool.Pool, id int, newName string) (int64, error) {
	// YOUR CODE HERE
	return 0, fmt.Errorf("not implemented")
}

// TODO 7: Delete a user by ID. Return the number of rows affected.
func deleteUser(ctx context.Context, pool *pgxpool.Pool, id int) (int64, error) {
	// YOUR CODE HERE
	return 0, fmt.Errorf("not implemented")
}

// TODO 8: Insert multiple users in a single transaction.
// If any insert fails, all inserts should be rolled back.
func insertUsersInTx(ctx context.Context, pool *pgxpool.Pool, users []User) error {
	// YOUR CODE HERE
	// Hint: Use pool.Begin(), then tx.Exec() for each user, then tx.Commit()
	// Don't forget to defer tx.Rollback() — it's a no-op after commit.
	return fmt.Errorf("not implemented")
}

func main() {
	ctx := context.Background()

	pool, err := connectDB(ctx)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer pool.Close()

	if err := createTable(ctx, pool); err != nil {
		log.Fatal("Failed to create table:", err)
	}

	// Clean slate
	pool.Exec(ctx, "DELETE FROM users")

	// Insert
	id, err := insertUser(ctx, pool, "Alice", "alice@example.com")
	if err != nil {
		log.Fatal("Insert failed:", err)
	}
	fmt.Println("Inserted user with ID:", id)

	insertUser(ctx, pool, "Bob", "bob@example.com")

	// Read one
	user, err := getUserByID(ctx, pool, id)
	if err != nil {
		log.Fatal("Get failed:", err)
	}
	fmt.Printf("Got user: %+v\n", user)

	// Read all
	users, err := getAllUsers(ctx, pool)
	if err != nil {
		log.Fatal("GetAll failed:", err)
	}
	fmt.Println("\nAll users:")
	for _, u := range users {
		fmt.Printf("  [%d] %s <%s> (created: %s)\n",
			u.ID, u.Name, u.Email, u.CreatedAt.Format(time.RFC3339))
	}

	// Update
	rows, _ := updateUserName(ctx, pool, id, "Alice Updated")
	fmt.Printf("\nUpdated %d row(s)\n", rows)

	// Transaction insert
	err = insertUsersInTx(ctx, pool, []User{
		{Name: "Charlie", Email: "charlie@example.com"},
		{Name: "Diana", Email: "diana@example.com"},
	})
	if err != nil {
		log.Fatal("Transaction failed:", err)
	}
	fmt.Println("\nAfter transaction insert:")
	users, _ = getAllUsers(ctx, pool)
	for _, u := range users {
		fmt.Printf("  [%d] %s <%s>\n", u.ID, u.Name, u.Email)
	}

	// Delete
	rows, _ = deleteUser(ctx, pool, id)
	fmt.Printf("\nDeleted %d row(s)\n", rows)

	// Verify
	user, _ = getUserByID(ctx, pool, id)
	fmt.Printf("User after delete: %v\n", user)
}
