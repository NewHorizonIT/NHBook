// Command seeding adds sample books to the database from the API config.
package main

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"log"

	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/infrastructure/database"
)

//go:embed seed.sql
var seedSQL string

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatalf("seed: %v", err)
	}
}

func run() error {
	cnf, err := config.Load(config.Path())
	if err != nil {
		return err
	}
	if !cnf.App.DevelopmentMode {
		return errors.New("sample data is only for development_mode: true")
	}
	db, err := database.InitDB(&cnf.Db)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() { _ = db.Close() }()

	if err := seed(db); err != nil {
		return err
	}
	fmt.Printf("Sample books are in database %s\n", cnf.Db.Name)
	return nil
}

type execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// seed sends all statements in one Exec, which Postgres runs as a single transaction.
func seed(db execer) error {
	_, err := db.Exec(seedSQL)
	return err
}
