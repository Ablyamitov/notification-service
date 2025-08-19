package database

import (
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
)

const postgres = "postgres"

func SetupConnection(dsn string, maxOpenConns, maxIdleConns, connMaxLifetime int) (*sqlx.DB, error) {
	db, err := sqlx.Connect(postgres, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to conntect database: %w", err)
	}

	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(time.Duration(connMaxLifetime) * time.Minute)

	return db, nil
}

func ApplyMigrations(migrationsPath, dbURL string) error {
	m, err := migrate.New("file://"+migrationsPath, dbURL)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %v", err)
	}

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to apply migrations: %v", err)
	}
	log.Println("migrations applied successfully")
	return nil
}
