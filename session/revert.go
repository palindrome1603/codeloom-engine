package session

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"codeloom-engine/storage"
)

// RevertService handles reverting session changes
type RevertService struct {
	db *storage.Database
}

// NewRevertService creates a new revert service
func NewRevertService(db *storage.Database) *RevertService {
	return &RevertService{db: db}
}

// CreateSnapshot creates a snapshot of files before changes
func (rs *RevertService) CreateSnapshot(ctx context.Context, sessionID SessionID, files []string) (*RevertInfo, error) {
	snapshot := make(map[string]string)

	for _, filePath := range files {
		// Read current file content
		content, err := os.ReadFile(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				snapshot[filePath] = "" // File doesn't exist yet
				continue
			}
			return nil, fmt.Errorf("failed to read %s: %w", filePath, err)
		}

		snapshot[filePath] = string(content)
	}

	// Serialize snapshot
	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize snapshot: %w", err)
	}

	snapshotStr := string(snapshotJSON)

	return &RevertInfo{
		Snapshot: &snapshotStr,
	}, nil
}

// Revert reverts changes made in a session
func (rs *RevertService) Revert(ctx context.Context, sessionID SessionID, revertInfo *RevertInfo) error {
	if revertInfo == nil || revertInfo.Snapshot == nil {
		return fmt.Errorf("no snapshot available for revert")
	}

	// Deserialize snapshot
	var snapshot map[string]string
	if err := json.Unmarshal([]byte(*revertInfo.Snapshot), &snapshot); err != nil {
		return fmt.Errorf("failed to deserialize snapshot: %w", err)
	}

	// Revert each file
	for filePath, content := range snapshot {
		if content == "" {
			// File didn't exist before, delete it
			if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("failed to delete %s: %w", filePath, err)
			}
		} else {
			// Restore original content
			// Ensure directory exists
			dir := filepath.Dir(filePath)
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", dir, err)
			}

			if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
				return fmt.Errorf("failed to write %s: %w", filePath, err)
			}
		}
	}

	return nil
}

// GetRevertPoint retrieves the revert point for a session
func (rs *RevertService) GetRevertPoint(ctx context.Context, sessionID SessionID) (*RevertInfo, error) {
	// Load session
	sessionRow, err := rs.db.GetSession(string(sessionID))
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// Parse revert info from session
	if sessionRow.Revert != nil && *sessionRow.Revert != "" {
		var revertInfo RevertInfo
		if err := json.Unmarshal([]byte(*sessionRow.Revert), &revertInfo); err != nil {
			return nil, fmt.Errorf("failed to parse revert info: %w", err)
		}
		return &revertInfo, nil
	}

	return nil, nil
}

// SetRevertPoint sets the revert point for a session
func (rs *RevertService) SetRevertPoint(ctx context.Context, sessionID SessionID, revertInfo *RevertInfo) error {
	// Serialize revert info
	revertJSON, err := json.Marshal(revertInfo)
	if err != nil {
		return fmt.Errorf("failed to serialize revert info: %w", err)
	}

	revertStr := string(revertJSON)

	// Update session in database
	sessionRow, err := rs.db.GetSession(string(sessionID))
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	sessionRow.Revert = &revertStr

	if err := rs.db.UpdateSession(*sessionRow); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

// CanRevert checks if a session can be reverted
func (rs *RevertService) CanRevert(ctx context.Context, sessionID SessionID) (bool, error) {
	revertInfo, err := rs.GetRevertPoint(ctx, sessionID)
	if err != nil {
		return false, err
	}

	return revertInfo != nil && revertInfo.Snapshot != nil, nil
}
