package container

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Manager manages container lifecycle for sessions
type Manager struct {
	client     *Client
	containers map[string]*ManagedContainer
	mu         sync.RWMutex
}

// ManagedContainer represents a managed container
type ManagedContainer struct {
	ID        string
	SessionID string
	Image     string
	CreatedAt time.Time
	Status    string
}

// NewManager creates a new container manager
func NewManager() (*Manager, error) {
	client, err := NewClient()
	if err != nil {
		return nil, err
	}

	return &Manager{
		client:     client,
		containers: make(map[string]*ManagedContainer),
	}, nil
}

// Close closes the manager and cleans up resources
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Stop all containers
	ctx := context.Background()
	for _, container := range m.containers {
		_ = m.client.StopContainer(ctx, container.ID, 10)
		_ = m.client.RemoveContainer(ctx, container.ID, true)
	}

	return m.client.Close()
}

// GetOrCreateContainer gets existing container or creates new one for session
func (m *Manager) GetOrCreateContainer(ctx context.Context, sessionID string, config *ContainerConfig) (*ManagedContainer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if container already exists for session
	if container, exists := m.containers[sessionID]; exists {
		return container, nil
	}

	// Create new container
	config.Name = fmt.Sprintf("opencode-session-%s", sessionID)
	containerID, err := m.client.CreateContainer(ctx, config)
	if err != nil {
		return nil, err
	}

	// Start container
	if err := m.client.StartContainer(ctx, containerID); err != nil {
		_ = m.client.RemoveContainer(ctx, containerID, true)
		return nil, err
	}

	// Track container
	container := &ManagedContainer{
		ID:        containerID,
		SessionID: sessionID,
		Image:     config.Image,
		CreatedAt: time.Now(),
		Status:    "running",
	}
	m.containers[sessionID] = container

	return container, nil
}

// ExecuteInContainer executes a command in the session's container
func (m *Manager) ExecuteInContainer(ctx context.Context, sessionID string, command []string) (string, error) {
	m.mu.RLock()
	container, exists := m.containers[sessionID]
	m.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("no container found for session %s", sessionID)
	}

	return m.client.ExecuteCommand(ctx, container.ID, command)
}

// GetLogs gets logs from the session's container
func (m *Manager) GetLogs(ctx context.Context, sessionID string) (string, error) {
	m.mu.RLock()
	container, exists := m.containers[sessionID]
	m.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("no container found for session %s", sessionID)
	}

	return m.client.ContainerLogs(ctx, container.ID)
}

// StopContainer stops a container for a session
func (m *Manager) StopContainer(ctx context.Context, sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	container, exists := m.containers[sessionID]
	if !exists {
		return fmt.Errorf("no container found for session %s", sessionID)
	}

	if err := m.client.StopContainer(ctx, container.ID, 10); err != nil {
		return err
	}

	container.Status = "stopped"
	return nil
}

// RemoveContainer removes a container for a session
func (m *Manager) RemoveContainer(ctx context.Context, sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	container, exists := m.containers[sessionID]
	if !exists {
		return fmt.Errorf("no container found for session %s", sessionID)
	}

	if err := m.client.RemoveContainer(ctx, container.ID, true); err != nil {
		return err
	}

	delete(m.containers, sessionID)
	return nil
}

// ListContainers lists all managed containers
func (m *Manager) ListContainers() []*ManagedContainer {
	m.mu.RLock()
	defer m.mu.RUnlock()

	containers := make([]*ManagedContainer, 0, len(m.containers))
	for _, container := range m.containers {
		containers = append(containers, container)
	}
	return containers
}
