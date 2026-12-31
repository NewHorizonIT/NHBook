package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	_ "github.com/lib/pq"
)

const connectTimeout = 5 * time.Second

func InitDB(cnf *config.DbConfig) (*sql.DB, error) {
	db, err := sql.Open("postgres", GetDNS(cnf))
	if err != nil {
		return nil, err
	}

	db.SetMaxIdleConns(cnf.MaxIdle)
	db.SetMaxOpenConns(cnf.MaxOpen)

	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

// GetDNS sets connect_timeout because lib/pq applies the context only to the TCP
// dial, not to the Postgres handshake that follows.
func GetDNS(cnf *config.DbConfig) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable connect_timeout=%d",
		cnf.Host, cnf.Port, cnf.User, cnf.Password, cnf.Name, int(connectTimeout.Seconds()))
}
