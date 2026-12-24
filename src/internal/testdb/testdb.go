// Package testdb gives integration tests a clean, migrated PostgreSQL database.
package testdb

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"gorm.io/gorm"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/config"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/database"
)

const (
	dbName  = "lasintetic_test"
	lockKey = 727001
)

var schemaOnce sync.Once

// New returns a connection to the test database with every table empty.
// The schema is rebuilt from src/migrations once per test binary.
// Connection settings come from PG_*, with the defaults of .env.example.
func New(t *testing.T) *gorm.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test: needs PostgreSQL")
	}

	server := connect(t, "postgres")

	// Go runs test packages in parallel; the lock lets only one use the database at a time.
	serverSQL, err := server.DB()
	must(t, err)
	lock, err := serverSQL.Conn(context.Background())
	must(t, err)
	t.Cleanup(func() { lock.Close() })
	_, err = lock.ExecContext(context.Background(), "SELECT pg_advisory_lock($1)", lockKey)
	must(t, err)

	var exists bool
	must(t, server.Raw("SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = ?)", dbName).Scan(&exists).Error)
	if !exists {
		must(t, server.Exec("CREATE DATABASE "+dbName).Error)
	}

	db := connect(t, dbName)
	schemaOnce.Do(func() { rebuildSchema(t, db) })
	must(t, db.Exec("TRUNCATE users RESTART IDENTITY CASCADE").Error)
	return db
}

func connect(t *testing.T, name string) *gorm.DB {
	t.Helper()
	db, err := database.Connect(context.Background(), config.Config{
		Env: "prod", // quieter query logs
		DB: config.DBConfig{
			Host:     env("PG_HOST", "localhost"),
			Port:     env("PG_PORT", "5432"),
			User:     env("PG_USER", "lasintetic"),
			Password: env("PG_PASSWORD", "lasintetic_dev"),
			Name:     name,
			SSLMode:  env("PG_SSL", "disable"),
		},
	})
	if err != nil {
		t.Fatalf("%v\nStart it with `docker compose up -d --wait postgres`, or skip these tests with -short.", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return db
}

func rebuildSchema(t *testing.T, db *gorm.DB) {
	t.Helper()
	must(t, db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public").Error)

	_, thisFile, _, _ := runtime.Caller(0)
	files, err := filepath.Glob(filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations", "*.up.sql"))
	must(t, err)
	if len(files) == 0 {
		t.Fatal("no migrations found")
	}
	sort.Strings(files)
	for _, file := range files {
		sql, err := os.ReadFile(file)
		must(t, err)
		if err := db.Exec(string(sql)).Error; err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(file), err)
		}
	}
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
