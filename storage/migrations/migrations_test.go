package migrations

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) (*sql.DB, func()) {
	tmpfile, err := os.CreateTemp("", "test-*.db")
	if err != nil {
		t.Fatal(err)
	}
	tmpfile.Close()

	db, err := sql.Open("sqlite3", tmpfile.Name())
	if err != nil {
		os.Remove(tmpfile.Name())
		t.Fatal(err)
	}

	cleanup := func() {
		db.Close()
		os.Remove(tmpfile.Name())
	}

	return db, cleanup
}

func TestNewMigrator(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	migrator := NewMigrator(db)
	if migrator == nil {
		t.Fatal("Expected migrator to be created")
	}
	if len(migrator.migrations) == 0 {
		t.Error("Expected migrations to be registered")
	}
}

func TestMigrate(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create base tables first (migrations need them)
	createBaseTables(db)

	migrator := NewMigrator(db)
	err := migrator.Migrate()
	if err != nil {
		t.Fatalf("Migration failed: %v", err)
	}

	// Verify migrations table exists
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query migrations table: %v", err)
	}

	if count == 0 {
		t.Error("Expected at least one migration to be applied")
	}
}

func TestCurrentVersion(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	migrator := NewMigrator(db)

	// Before any migrations
	err := migrator.createMigrationsTable()
	if err != nil {
		t.Fatal(err)
	}

	version, err := migrator.currentVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version != 0 {
		t.Errorf("Expected version 0, got %d", version)
	}

	// Create base tables
	createBaseTables(db)

	// After migration
	err = migrator.Migrate()
	if err != nil {
		t.Fatal(err)
	}

	version, err = migrator.currentVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version < 1 {
		t.Errorf("Expected version >= 1, got %d", version)
	}
}

func TestIdempotentMigrations(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create base tables
	createBaseTables(db)

	migrator := NewMigrator(db)

	// Run migrations twice
	err := migrator.Migrate()
	if err != nil {
		t.Fatalf("First migration failed: %v", err)
	}

	err = migrator.Migrate()
	if err != nil {
		t.Fatalf("Second migration failed: %v", err)
	}

	// Should still be same version
	version, err := migrator.currentVersion()
	if err != nil {
		t.Fatal(err)
	}

	if version != 2 { // Expecting 2 migrations
		t.Errorf("Expected version 2, got %d", version)
	}
}

func createBaseTables(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		created_at BIGINT NOT NULL,
		updated_at BIGINT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		role TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at BIGINT NOT NULL
	);
	`
	_, err := db.Exec(schema)
	return err
}
