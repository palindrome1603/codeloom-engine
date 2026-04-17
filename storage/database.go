package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Database represents a SQLite database connection
type Database struct {
	db *sql.DB
}

// New creates a new database connection
func New(path string) (*Database, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	d := &Database{db: db}

	// Initialize schema
	if err := d.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return d, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}

// initSchema creates the database tables
func (d *Database) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS session (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL,
		workspace_id TEXT,
		parent_id TEXT,
		slug TEXT NOT NULL,
		directory TEXT NOT NULL,
		title TEXT NOT NULL,
		version TEXT NOT NULL,
		permission TEXT,
		share_url TEXT,
		summary_additions INTEGER,
		summary_deletions INTEGER,
		summary_files INTEGER,
		summary_diffs TEXT,
		revert TEXT,
		time_created INTEGER NOT NULL,
		time_updated INTEGER NOT NULL,
		time_compacting INTEGER,
		time_archived INTEGER
	);

	CREATE INDEX IF NOT EXISTS idx_session_project ON session(project_id);
	CREATE INDEX IF NOT EXISTS idx_session_workspace ON session(workspace_id);

	CREATE TABLE IF NOT EXISTS message (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		role TEXT NOT NULL,
		time_created INTEGER NOT NULL,
		time_updated INTEGER NOT NULL,
		FOREIGN KEY (session_id) REFERENCES session(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_message_session ON message(session_id, time_created);

	CREATE TABLE IF NOT EXISTS part (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		message_id TEXT NOT NULL,
		type TEXT NOT NULL,
		content TEXT NOT NULL,
		time_created INTEGER NOT NULL,
		FOREIGN KEY (message_id) REFERENCES message(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_part_message ON part(message_id, time_created);
	`

	_, err := d.db.Exec(schema)
	return err
}

// SessionRow represents a session database row
type SessionRow struct {
	ID               string
	ProjectID        string
	WorkspaceID      *string
	ParentID         *string
	Slug             string
	Directory        string
	Title            string
	Version          string
	Permission       *string
	ShareURL         *string
	SummaryAdditions *int
	SummaryDeletions *int
	SummaryFiles     *int
	SummaryDiffs     *string
	Revert           *string
	TimeCreated      int64
	TimeUpdated      int64
	TimeCompacting   *int64
	TimeArchived     *int64
}

// MessageRow represents a message database row
type MessageRow struct {
	ID          string
	SessionID   string
	Role        string
	TimeCreated int64
	TimeUpdated int64
}

// PartRow represents a part database row
type PartRow struct {
	ID          string
	SessionID   string
	MessageID   string
	Type        string
	Content     string
	TimeCreated int64
}

// JSONMarshal marshals data to JSON string
func JSONMarshal(v any) (string, error) {
	if v == nil {
		return "", nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// JSONUnmarshal unmarshals JSON string to data
func JSONUnmarshal(s string, v any) error {
	if s == "" {
		return nil
	}
	return json.Unmarshal([]byte(s), v)
}

// Now returns current Unix timestamp
func Now() int64 {
	return time.Now().Unix()
}
