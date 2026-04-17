package migrations

import (
	"database/sql"
	"fmt"
	"sort"
	"time"
)

type Migration struct {
	Version int
	Name    string
	SQL     string
}

type Migrator struct {
	db         *sql.DB
	migrations []Migration
}

func NewMigrator(db *sql.DB) *Migrator {
	return &Migrator{
		db: db,
		migrations: []Migration{
			{Version: 1, Name: "add_indexes", SQL: Migration001},
			{Version: 2, Name: "add_user_fields", SQL: Migration002},
		},
	}
}

func (m *Migrator) Migrate() error {
	if err := m.createMigrationsTable(); err != nil {
		return err
	}

	version, err := m.currentVersion()
	if err != nil {
		return err
	}

	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].Version < m.migrations[j].Version
	})

	for _, migration := range m.migrations {
		if migration.Version <= version {
			continue
		}

		if err := m.applyMigration(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", migration.Version, err)
		}

		fmt.Printf("Applied migration %d: %s\n", migration.Version, migration.Name)
	}

	return nil
}

func (m *Migrator) createMigrationsTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at INTEGER NOT NULL
		)
	`
	_, err := m.db.Exec(query)
	return err
}

func (m *Migrator) currentVersion() (int, error) {
	var version int
	err := m.db.QueryRow(`
		SELECT COALESCE(MAX(version), 0) FROM schema_migrations
	`).Scan(&version)
	return version, err
}

func (m *Migrator) applyMigration(migration Migration) error {
	tx, err := m.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(migration.SQL); err != nil {
		return err
	}

	_, err = tx.Exec(`
		INSERT INTO schema_migrations (version, name, applied_at)
		VALUES (?, ?, ?)
	`, migration.Version, migration.Name, time.Now().Unix())
	if err != nil {
		return err
	}

	return tx.Commit()
}

const Migration001 = `
-- Sessions table indexes
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_created_at ON sessions(created_at);
CREATE INDEX IF NOT EXISTS idx_sessions_updated_at ON sessions(updated_at);

-- Messages table indexes
CREATE INDEX IF NOT EXISTS idx_messages_session_id ON messages(session_id);
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at);

-- Composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_sessions_user_created 
  ON sessions(user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_messages_session_created 
  ON messages(session_id, created_at);
`

const Migration002 = `
-- Add status column to sessions (SQLite doesn't support IF NOT EXISTS in ALTER TABLE)
-- Check if column exists before adding
CREATE TABLE IF NOT EXISTS sessions_new (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL,
	created_at BIGINT NOT NULL,
	updated_at BIGINT NOT NULL,
	status TEXT DEFAULT 'active'
);

INSERT OR IGNORE INTO sessions_new (id, user_id, created_at, updated_at, status)
SELECT id, user_id, created_at, updated_at, 'active' FROM sessions;

DROP TABLE sessions;
ALTER TABLE sessions_new RENAME TO sessions;
`
