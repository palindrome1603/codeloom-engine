package session

// SessionID represents a unique session identifier
type SessionID string

// MakeSessionID creates a new SessionID
func MakeSessionID(id string) SessionID {
	return SessionID(id)
}

// MessageID represents a unique message identifier
type MessageID string

// MakeMessageID creates a new MessageID
func MakeMessageID(id string) MessageID {
	return MessageID(id)
}

// PartID represents a unique part identifier
type PartID string

// MakePartID creates a new PartID
func MakePartID(id string) PartID {
	return PartID(id)
}

// ProjectID represents a project identifier
type ProjectID string

// WorkspaceID represents a workspace identifier
type WorkspaceID string
