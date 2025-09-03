package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	_ "github.com/lib/pq"
)

// ConnectDBFromEnv reads required DB env vars and returns a *sql.DB.
// It prefers DATABASE_URL (if present, typical for Supabase) and still supports DB_HOST/DB_USER style vars.
func ConnectDBFromEnv() (*sql.DB, error) {
	// If DATABASE_URL is provided (as Supabase often gives), use it directly.
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		// Use the URL directly as DSN — lib/pq supports connection URLs
		db, err := sql.Open("postgres", dbURL)
		if err != nil {
			return nil, fmt.Errorf("sql.Open with DATABASE_URL failed: %w", err)
		}
		// Set sensible pool defaults (allow override with env)
		db.SetMaxOpenConns(getenvDefaultInt("DB_MAX_OPEN_CONNS", 25))
		db.SetMaxIdleConns(getenvDefaultInt("DB_MAX_IDLE_CONNS", 5))
		db.SetConnMaxLifetime(time.Duration(getenvDefaultInt("DB_CONN_MAX_LIFETIME_MIN", 5)) * time.Minute)

		// Ping with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("db ping failed using DATABASE_URL: %w", err)
		}
		log.Println("Connected to DB via DATABASE_URL")
		return db, nil
	}

	// Fallback: read DB_* individual parts
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE") // optional; can be empty

	if host == "" || port == "" || user == "" || password == "" || dbname == "" {
		return nil, fmt.Errorf("missing required DB env vars; ensure DATABASE_URL or DB_HOST+DB_PORT+DB_USER+DB_PASSWORD+DB_NAME are set")
	}

	// Build DSN for lib/pq (Postgres)
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql.Open error: %w", err)
	}

	db.SetMaxOpenConns(getenvDefaultInt("DB_MAX_OPEN_CONNS", 25))
	db.SetMaxIdleConns(getenvDefaultInt("DB_MAX_IDLE_CONNS", 5))
	db.SetConnMaxLifetime(time.Duration(getenvDefaultInt("DB_CONN_MAX_LIFETIME_MIN", 5)) * time.Minute)

	// Ping with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("db ping failed: %w", err)
	}

	log.Printf("Connected to DB host=%s dbname=%s sslmode=%s", host, dbname, sslmode)
	return db, nil
}

func getenvDefaultInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}
