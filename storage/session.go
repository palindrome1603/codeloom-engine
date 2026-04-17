package storage

import (
	"database/sql"
	"fmt"
)

// InsertSession inserts a new session
func (d *Database) InsertSession(row SessionRow) error {
	query := `
		INSERT INTO session (
			id, project_id, workspace_id, parent_id, slug, directory,
			title, version, permission, share_url,
			summary_additions, summary_deletions, summary_files, summary_diffs,
			revert, time_created, time_updated, time_compacting, time_archived
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query,
		row.ID, row.ProjectID, row.WorkspaceID, row.ParentID, row.Slug, row.Directory,
		row.Title, row.Version, row.Permission, row.ShareURL,
		row.SummaryAdditions, row.SummaryDeletions, row.SummaryFiles, row.SummaryDiffs,
		row.Revert, row.TimeCreated, row.TimeUpdated, row.TimeCompacting, row.TimeArchived,
	)

	if err != nil {
		return fmt.Errorf("failed to insert session: %w", err)
	}

	return nil
}

// GetSession retrieves a session by ID
func (d *Database) GetSession(id string) (*SessionRow, error) {
	query := `
		SELECT id, project_id, workspace_id, parent_id, slug, directory,
			   title, version, permission, share_url,
			   summary_additions, summary_deletions, summary_files, summary_diffs,
			   revert, time_created, time_updated, time_compacting, time_archived
		FROM session
		WHERE id = ?
	`

	row := &SessionRow{}
	err := d.db.QueryRow(query, id).Scan(
		&row.ID, &row.ProjectID, &row.WorkspaceID, &row.ParentID, &row.Slug, &row.Directory,
		&row.Title, &row.Version, &row.Permission, &row.ShareURL,
		&row.SummaryAdditions, &row.SummaryDeletions, &row.SummaryFiles, &row.SummaryDiffs,
		&row.Revert, &row.TimeCreated, &row.TimeUpdated, &row.TimeCompacting, &row.TimeArchived,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("session not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return row, nil
}

// ListSessions retrieves sessions with optional filters
func (d *Database) ListSessions(projectID *string, limit, offset int) ([]SessionRow, error) {
	query := `
		SELECT id, project_id, workspace_id, parent_id, slug, directory,
			   title, version, permission, share_url,
			   summary_additions, summary_deletions, summary_files, summary_diffs,
			   revert, time_created, time_updated, time_compacting, time_archived
		FROM session
	`

	args := []any{}
	if projectID != nil {
		query += " WHERE project_id = ?"
		args = append(args, *projectID)
	}

	query += " ORDER BY time_updated DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []SessionRow
	for rows.Next() {
		var row SessionRow
		err := rows.Scan(
			&row.ID, &row.ProjectID, &row.WorkspaceID, &row.ParentID, &row.Slug, &row.Directory,
			&row.Title, &row.Version, &row.Permission, &row.ShareURL,
			&row.SummaryAdditions, &row.SummaryDeletions, &row.SummaryFiles, &row.SummaryDiffs,
			&row.Revert, &row.TimeCreated, &row.TimeUpdated, &row.TimeCompacting, &row.TimeArchived,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan session: %w", err)
		}
		sessions = append(sessions, row)
	}

	return sessions, nil
}

// UpdateSession updates a session
func (d *Database) UpdateSession(row SessionRow) error {
	query := `
		UPDATE session SET
			title = ?,
			summary_additions = ?,
			summary_deletions = ?,
			summary_files = ?,
			summary_diffs = ?,
			time_updated = ?
		WHERE id = ?
	`

	_, err := d.db.Exec(query,
		row.Title,
		row.SummaryAdditions, row.SummaryDeletions, row.SummaryFiles, row.SummaryDiffs,
		row.TimeUpdated,
		row.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

// DeleteSession deletes a session
func (d *Database) DeleteSession(id string) error {
	_, err := d.db.Exec("DELETE FROM session WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}
