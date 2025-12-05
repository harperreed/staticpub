// ABOUTME: Tests for foreign key enforcement in the database
// ABOUTME: Verifies that foreign key constraints are properly enabled and working
package database

import (
	"os"
	"testing"
)

func TestForeignKeyEnforcement(t *testing.T) {
	// Create temporary database
	tmpFile, err := os.CreateTemp("", "test-*.db")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	// Initialize database
	db, err := Init(tmpFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Verify foreign keys are enabled
	var fkEnabled int
	err = db.QueryRow("PRAGMA foreign_keys").Scan(&fkEnabled)
	if err != nil {
		t.Fatalf("failed to check foreign key status: %v", err)
	}

	if fkEnabled != 1 {
		t.Errorf("foreign keys not enabled: got %d, want 1", fkEnabled)
	}

	// Test that foreign key constraint is enforced
	// Try to insert a site with non-existent user_id
	_, err = db.Exec(`
		INSERT INTO sites (user_id, site_url, repo_url)
		VALUES (999, 'https://example.com', 'https://github.com/example/repo')
	`)
	if err == nil {
		t.Error("expected foreign key constraint violation, but insert succeeded")
	}
}

func TestMigrationTracking(t *testing.T) {
	// Create temporary database
	tmpFile, err := os.CreateTemp("", "test-*.db")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	// Initialize database
	db, err := Init(tmpFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Verify schema_migrations table exists
	var tableName string
	err = db.QueryRow(`
		SELECT name FROM sqlite_master
		WHERE type='table' AND name='schema_migrations'
	`).Scan(&tableName)
	if err != nil {
		t.Fatalf("schema_migrations table not found: %v", err)
	}

	// Verify migration was recorded
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 1").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query schema_migrations: %v", err)
	}

	if count != 1 {
		t.Errorf("expected 1 migration record, got %d", count)
	}

	// Verify applied_at timestamp exists
	var appliedAt string
	err = db.QueryRow("SELECT applied_at FROM schema_migrations WHERE version = 1").Scan(&appliedAt)
	if err != nil {
		t.Fatalf("failed to get applied_at: %v", err)
	}

	if appliedAt == "" {
		t.Error("applied_at timestamp is empty")
	}
}

func TestMigrationIdempotency(t *testing.T) {
	// Create temporary database
	tmpFile, err := os.CreateTemp("", "test-*.db")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	// Initialize database twice
	db, err := Init(tmpFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	db.Close()

	// Run migrations again
	db, err = Init(tmpFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Verify only one migration record exists
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 1").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query schema_migrations: %v", err)
	}

	if count != 1 {
		t.Errorf("expected 1 migration record after re-running migrations, got %d", count)
	}
}
