package storage

import (
	"fmt"
)

// InsertMessage inserts a new message
func (d *Database) InsertMessage(row MessageRow) error {
	query := `
		INSERT INTO message (id, session_id, role, time_created, time_updated)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query, row.ID, row.SessionID, row.Role, row.TimeCreated, row.TimeUpdated)
	if err != nil {
		return fmt.Errorf("failed to insert message: %w", err)
	}

	return nil
}

// GetMessages retrieves all messages for a session
func (d *Database) GetMessages(sessionID string) ([]MessageRow, error) {
	query := `
		SELECT id, session_id, role, time_created, time_updated
		FROM message
		WHERE session_id = ?
		ORDER BY time_created ASC
	`

	rows, err := d.db.Query(query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}
	defer rows.Close()

	var messages []MessageRow
	for rows.Next() {
		var row MessageRow
		err := rows.Scan(&row.ID, &row.SessionID, &row.Role, &row.TimeCreated, &row.TimeUpdated)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message: %w", err)
		}
		messages = append(messages, row)
	}

	return messages, nil
}

// InsertPart inserts a new part
func (d *Database) InsertPart(row PartRow) error {
	query := `
		INSERT INTO part (id, session_id, message_id, type, content, time_created)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query, row.ID, row.SessionID, row.MessageID, row.Type, row.Content, row.TimeCreated)
	if err != nil {
		return fmt.Errorf("failed to insert part: %w", err)
	}

	return nil
}

// GetParts retrieves all parts for a message
func (d *Database) GetParts(messageID string) ([]PartRow, error) {
	query := `
		SELECT id, session_id, message_id, type, content, time_created
		FROM part
		WHERE message_id = ?
		ORDER BY time_created ASC
	`

	rows, err := d.db.Query(query, messageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get parts: %w", err)
	}
	defer rows.Close()

	var parts []PartRow
	for rows.Next() {
		var row PartRow
		err := rows.Scan(&row.ID, &row.SessionID, &row.MessageID, &row.Type, &row.Content, &row.TimeCreated)
		if err != nil {
			return nil, fmt.Errorf("failed to scan part: %w", err)
		}
		parts = append(parts, row)
	}

	return parts, nil
}

// GetSessionParts retrieves all parts for a session
func (d *Database) GetSessionParts(sessionID string) ([]PartRow, error) {
	query := `
		SELECT id, session_id, message_id, type, content, time_created
		FROM part
		WHERE session_id = ?
		ORDER BY time_created ASC
	`

	rows, err := d.db.Query(query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session parts: %w", err)
	}
	defer rows.Close()

	var parts []PartRow
	for rows.Next() {
		var row PartRow
		err := rows.Scan(&row.ID, &row.SessionID, &row.MessageID, &row.Type, &row.Content, &row.TimeCreated)
		if err != nil {
			return nil, fmt.Errorf("failed to scan part: %w", err)
		}
		parts = append(parts, row)
	}

	return parts, nil
}
