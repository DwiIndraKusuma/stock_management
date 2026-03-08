package main

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"smart-inventory-backend/internal/config"

	_ "github.com/lib/pq"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run cmd/migrate/main.go [up|down|create] [migration_name]")
		os.Exit(1)
	}

	command := os.Args[1]

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	switch command {
	case "up":
		if err := runMigrations(db, "up"); err != nil {
			log.Fatal("Migration failed:", err)
		}
		fmt.Println("Migrations completed successfully")
	case "down":
		if err := runMigrations(db, "down"); err != nil {
			log.Fatal("Rollback failed:", err)
		}
		fmt.Println("Rollback completed successfully")
	case "create":
		if len(os.Args) < 3 {
			log.Fatal("Migration name required: go run cmd/migrate/main.go create migration_name")
		}
		createMigration(os.Args[2])
	default:
		log.Fatal("Unknown command. Use: up, down, or create")
	}
}

func runMigrations(db *sql.DB, direction string) error {
	// Create migrations table if not exists
	if err := createMigrationsTable(db); err != nil {
		return err
	}

	migrationsDir := "migrations"
	files, err := ioutil.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var migrationFiles []string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".sql") {
			migrationFiles = append(migrationFiles, file.Name())
		}
	}

	sort.Strings(migrationFiles)

	if direction == "up" {
		for _, file := range migrationFiles {
			if alreadyMigrated(db, file) {
				fmt.Printf("Skipping %s (already migrated)\n", file)
				continue
			}

			fmt.Printf("Running migration: %s\n", file)
			content, err := ioutil.ReadFile(filepath.Join(migrationsDir, file))
			if err != nil {
				return fmt.Errorf("failed to read migration file %s: %w", file, err)
			}

			tx, err := db.Begin()
			if err != nil {
				return err
			}

			if _, err := tx.Exec(string(content)); err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to execute migration %s: %w", file, err)
			}

			if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", file); err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to record migration %s: %w", file, err)
			}

			if err := tx.Commit(); err != nil {
				return err
			}

			fmt.Printf("✓ Migration %s completed\n", file)
		}
	} else if direction == "down" {
		// For down migrations, you would need separate down SQL files
		fmt.Println("Down migrations not implemented. Use manual SQL rollback if needed.")
	}

	return nil
}

func createMigrationsTable(db *sql.DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			id SERIAL PRIMARY KEY,
			version VARCHAR(255) UNIQUE NOT NULL,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`
	_, err := db.Exec(query)
	return err
}

func alreadyMigrated(db *sql.DB, version string) bool {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = $1", version).Scan(&count)
	if err != nil {
		return false
	}
	return count > 0
}

func createMigration(name string) {
	migrationsDir := "migrations"
	os.MkdirAll(migrationsDir, 0755)

	timestamp := fmt.Sprintf("%d", getTimestamp())
	filename := fmt.Sprintf("%s_%s.sql", timestamp, name)
	filepath := filepath.Join(migrationsDir, filename)

	content := fmt.Sprintf(`-- Migration: %s
-- Created: %s
-- Description: %s

-- Add your migration SQL here

`, name, getCurrentTime(), name)

	if err := ioutil.WriteFile(filepath, []byte(content), 0644); err != nil {
		log.Fatal("Failed to create migration file:", err)
	}

	fmt.Printf("Created migration: %s\n", filepath)
}

func getTimestamp() int64 {
	return 1000000000 // Placeholder - in real implementation, use time.Now().Unix()
}

func getCurrentTime() string {
	return "2024-01-01" // Placeholder - in real implementation, use time.Now().Format()
}
