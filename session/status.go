package session

// Status represents the current state of a session
type Status string

const (
	StatusIdle       Status = "idle"
	StatusProcessing Status = "processing"
	StatusWaiting    Status = "waiting"    // Waiting for user input
	StatusError      Status = "error"
	StatusCompacting Status = "compacting" // Context compaction in progress
)

// SessionStatus tracks the runtime status of a session
type SessionStatus struct {
	SessionID   SessionID
	Status      Status
	CurrentStep string  // What the AI is currently doing
	Progress    float64 // 0.0 to 1.0
	Error       string  // Error message if status is error
}

// StatusTracker tracks session statuses
type StatusTracker struct {
	statuses map[SessionID]*SessionStatus
}

// NewStatusTracker creates a new status tracker
func NewStatusTracker() *StatusTracker {
	return &StatusTracker{
		statuses: make(map[SessionID]*SessionStatus),
	}
}

// SetStatus updates the status for a session
func (st *StatusTracker) SetStatus(sessionID SessionID, status Status) {
	if s, ok := st.statuses[sessionID]; ok {
		s.Status = status
	} else {
		st.statuses[sessionID] = &SessionStatus{
			SessionID: sessionID,
			Status:    status,
		}
	}
}

// SetStep updates the current step
func (st *StatusTracker) SetStep(sessionID SessionID, step string) {
	if s, ok := st.statuses[sessionID]; ok {
		s.CurrentStep = step
	} else {
		st.statuses[sessionID] = &SessionStatus{
			SessionID:   sessionID,
			Status:      StatusProcessing,
			CurrentStep: step,
		}
	}
}

// SetProgress updates the progress
func (st *StatusTracker) SetProgress(sessionID SessionID, progress float64) {
	if s, ok := st.statuses[sessionID]; ok {
		s.Progress = progress
	}
}

// SetError sets an error status
func (st *StatusTracker) SetError(sessionID SessionID, err error) {
	if s, ok := st.statuses[sessionID]; ok {
		s.Status = StatusError
		s.Error = err.Error()
	} else {
		st.statuses[sessionID] = &SessionStatus{
			SessionID: sessionID,
			Status:    StatusError,
			Error:     err.Error(),
		}
	}
}

// GetStatus retrieves the status for a session
func (st *StatusTracker) GetStatus(sessionID SessionID) *SessionStatus {
	return st.statuses[sessionID]
}

// Clear removes status tracking for a session
func (st *StatusTracker) Clear(sessionID SessionID) {
	delete(st.statuses, sessionID)
}
