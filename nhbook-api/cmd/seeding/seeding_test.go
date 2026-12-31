package main

import (
	"database/sql"
	"os"
	"testing"
)

// Needs a migrated Postgres database in TEST_DATABASE_URL. Everything is rolled back.
func TestSeedCanRunAgain(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()

	// A category that was already there under its own ID must not break the books.
	if _, err := tx.Exec(`INSERT INTO categories (name) VALUES ('Văn học') ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	if err := seed(tx); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`UPDATE books SET stock = 7 WHERE title = 'Clean Code' AND id::text LIKE 'c0000000-%'`); err != nil {
		t.Fatal(err)
	}
	if err := seed(tx); err != nil {
		t.Fatalf("second run: %v", err)
	}

	var books, stock int
	if err := tx.QueryRow(`SELECT count(*), sum(stock) FILTER (WHERE title = 'Clean Code') FROM books WHERE id::text LIKE 'c0000000-%'`).Scan(&books, &stock); err != nil {
		t.Fatal(err)
	}
	if books != 5 || stock != 7 {
		t.Errorf("got %d books and stock %d, want 5 books and the changed stock 7 kept", books, stock)
	}
}
