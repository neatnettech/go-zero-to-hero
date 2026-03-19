//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID        int
	Name      string
	Email     string
	CreatedAt time.Time
}

func connectDB(ctx context.Context) (*pgxpool.Pool, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/goexercises?sslmode=disable"
	}
	return pgxpool.New(ctx, dsn)
}

func createTable(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	return err
}

func insertUser(ctx context.Context, pool *pgxpool.Pool, name, email string) (int, error) {
	var id int
	err := pool.QueryRow(ctx,
		"INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id",
		name, email,
	).Scan(&id)
	return id, err
}

func getUserByID(ctx context.Context, pool *pgxpool.Pool, id int) (*User, error) {
	var u User
	err := pool.QueryRow(ctx,
		"SELECT id, name, email, created_at FROM users WHERE id = $1", id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func getAllUsers(ctx context.Context, pool *pgxpool.Pool) ([]User, error) {
	rows, err := pool.Query(ctx,
		"SELECT id, name, email, created_at FROM users ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func updateUserName(ctx context.Context, pool *pgxpool.Pool, id int, newName string) (int64, error) {
	tag, err := pool.Exec(ctx, "UPDATE users SET name = $1 WHERE id = $2", newName, id)
	return tag.RowsAffected(), err
}

func deleteUser(ctx context.Context, pool *pgxpool.Pool, id int) (int64, error) {
	tag, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	return tag.RowsAffected(), err
}

func insertUsersInTx(ctx context.Context, pool *pgxpool.Pool, users []User) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, u := range users {
		_, err := tx.Exec(ctx,
			"INSERT INTO users (name, email) VALUES ($1, $2)",
			u.Name, u.Email,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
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
