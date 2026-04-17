package lsp

import (
	"fmt"
	"path/filepath"
	"sync"
)

// Manager manages LSP clients for different languages
type Manager struct {
	servers map[string]*Client
	mu      sync.RWMutex
	rootDir string
}

// ServerConfig represents configuration for an LSP server
type ServerConfig struct {
	Command string
	Args    []string
	Exts    []string
}

var serverConfigs = map[string]ServerConfig{
	"typescript": {
		Command: "typescript-language-server",
		Args:    []string{"--stdio"},
		Exts:    []string{".ts", ".tsx", ".js", ".jsx"},
	},
	"python": {
		Command: "pyright-langserver",
		Args:    []string{"--stdio"},
		Exts:    []string{".py"},
	},
	"go": {
		Command: "gopls",
		Args:    []string{},
		Exts:    []string{".go"},
	},
	"rust": {
		Command: "rust-analyzer",
		Args:    []string{},
		Exts:    []string{".rs"},
	},
	"java": {
		Command: "jdtls",
		Args:    []string{},
		Exts:    []string{".java"},
	},
}

// NewManager creates a new LSP manager
func NewManager(rootDir string) *Manager {
	return &Manager{
		servers: make(map[string]*Client),
		rootDir: rootDir,
	}
}

// GetServerForFile gets or creates an LSP server for a file
func (m *Manager) GetServerForFile(filePath string) (*Client, error) {
	ext := filepath.Ext(filePath)
	
	// Find language by extension
	var language string
	for lang, config := range serverConfigs {
		for _, e := range config.Exts {
			if e == ext {
				language = lang
				break
			}
		}
		if language != "" {
			break
		}
	}

	if language == "" {
		return nil, fmt.Errorf("no LSP server configured for extension: %s", ext)
	}

	return m.GetServer(language)
}

// GetServer gets or creates an LSP server for a language
func (m *Manager) GetServer(language string) (*Client, error) {
	m.mu.RLock()
	server, exists := m.servers[language]
	m.mu.RUnlock()

	if exists {
		return server, nil
	}

	// Create new server
	m.mu.Lock()
	defer m.mu.Unlock()

	// Double-check (another goroutine might have created it)
	if server, exists := m.servers[language]; exists {
		return server, nil
	}

	config, ok := serverConfigs[language]
	if !ok {
		return nil, fmt.Errorf("no configuration for language: %s", language)
	}

	client, err := NewClient(config.Command, config.Args, m.rootDir)
	if err != nil {
		return nil, fmt.Errorf("failed to start %s LSP server: %w", language, err)
	}

	m.servers[language] = client
	return client, nil
}

// Close closes all LSP servers
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, server := range m.servers {
		server.Close()
	}

	m.servers = make(map[string]*Client)
	return nil
}

// ShutdownServer shuts down a specific language server
func (m *Manager) ShutdownServer(language string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	server, exists := m.servers[language]
	if !exists {
		return nil
	}

	if err := server.Close(); err != nil {
		return err
	}

	delete(m.servers, language)
	return nil
}

// ListServers returns list of active language servers
func (m *Manager) ListServers() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	languages := make([]string, 0, len(m.servers))
	for lang := range m.servers {
		languages = append(languages, lang)
	}
	return languages
}
