package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"codeloom-engine/agent"
	"codeloom-engine/provider"
	"codeloom-engine/session"
	"codeloom-engine/storage"
	"codeloom-engine/tool"
)

// Server handles HTTP requests
type Server struct {
	db         *storage.Database
	provider   provider.Provider
	tools      tool.Registry
	agents     agent.Service
	sessionSvc session.Service
	promptSvc  *session.PromptService
	port       string
}

// Config configures the server
type Config struct {
	Port     string
	DBPath   string
	Provider provider.Provider
	WorkDir  string // Working directory for code verification
}

// New creates a new server
func New(config Config) (*Server, error) {
	// Initialize database
	db, err := storage.New(config.DBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize tools
	tools := tool.NewRegistry()

	// Initialize agents
	agents := agent.NewService()

	// Initialize session service
	sessionSvc := session.NewService(db, config.Provider, tools)

	// Set default work directory if not provided
	workDir := config.WorkDir
	if workDir == "" {
		workDir = "." // Default to current directory
	}

	// Initialize prompt service
	promptSvc := session.NewPromptService(db, config.Provider, tools, agents, workDir)

	// Wire up agent tool to call subagents
	agentTool, err := tools.Get("agent")
	if err == nil {
		if at, ok := agentTool.(*tool.AgentTool); ok {
			at.SetAgentCaller(func(ctx context.Context, agentName string, prompt string, sessionID string) (string, error) {
				// Call the subagent through prompt service
				return promptSvc.CallSubagent(ctx, agentName, prompt, session.SessionID(sessionID))
			})
		}
	}

	return &Server{
		db:         db,
		provider:   config.Provider,
		tools:      tools,
		agents:     agents,
		sessionSvc: sessionSvc,
		promptSvc:  promptSvc,
		port:       config.Port,
	}, nil
}

// Start starts the HTTP server
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/sessions", s.handleSessions)
	mux.HandleFunc("/api/sessions/create", s.handleCreateSession)
	mux.HandleFunc("/api/sessions/{id}", s.handleGetSession)
	mux.HandleFunc("/api/sessions/{id}/messages", s.handleGetMessages)
	mux.HandleFunc("/api/prompt", s.handlePrompt)
	mux.HandleFunc("/api/agents", s.handleAgents)
	mux.HandleFunc("/api/tools", s.handleTools)

	// WebSocket for streaming
	mux.HandleFunc("/ws", s.handleWebSocket)

	// Static files (web UI)
	mux.Handle("/", http.FileServer(http.Dir("./web")))

	// CORS middleware
	handler := corsMiddleware(mux)

	addr := ":" + s.port
	fmt.Printf("🚀 Codeloom server starting on http://localhost%s\n", addr)
	fmt.Printf("📊 Dashboard: http://localhost%s\n", addr)
	fmt.Printf("🔌 WebSocket: ws://localhost%s/ws\n", addr)

	return http.ListenAndServe(addr, handler)
}

// Close closes the server and cleanup resources
func (s *Server) Close() error {
	return s.db.Close()
}

// corsMiddleware adds CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// writeJSON writes JSON response
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes error response
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// CreateSessionRequest is the request to create a session
type CreateSessionRequest struct {
	Title     string `json:"title"`
	Directory string `json:"directory"`
	ProjectID string `json:"project_id"`
}

// PromptRequest is the request to prompt the AI
type PromptRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
	Agent     string `json:"agent"`
	Model     string `json:"model"`
}

// SessionResponse is the response for a session
type SessionResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Directory string    `json:"directory"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MessageResponse is the response for a message
type MessageResponse struct {
	ID        string                   `json:"id"`
	SessionID string                   `json:"session_id"`
	Role      string                   `json:"role"`
	Content   string                   `json:"content"`
	Parts     []map[string]interface{} `json:"parts"`
	CreatedAt time.Time                `json:"created_at"`
}

// handleSessions lists all sessions
func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ctx := context.Background()
	sessions, err := s.sessionSvc.List(ctx, session.ListInput{Limit: 100})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]SessionResponse, len(sessions))
	for i, sess := range sessions {
		response[i] = SessionResponse{
			ID:        string(sess.ID),
			Title:     sess.Title,
			Directory: sess.Directory,
			CreatedAt: time.Unix(sess.Time.Created, 0),
			UpdatedAt: time.Unix(sess.Time.Updated, 0),
		}
	}

	writeJSON(w, http.StatusOK, response)
}

// handleCreateSession creates a new session
func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()
	sess, err := s.sessionSvc.Create(ctx, session.CreateInput{
		Title:     req.Title,
		Directory: req.Directory,
		ProjectID: session.ProjectID(req.ProjectID),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := SessionResponse{
		ID:        string(sess.ID),
		Title:     sess.Title,
		Directory: sess.Directory,
		CreatedAt: time.Unix(sess.Time.Created, 0),
		UpdatedAt: time.Unix(sess.Time.Updated, 0),
	}

	writeJSON(w, http.StatusCreated, response)
}

// handleGetSession gets a session by ID
func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	sessionID := r.PathValue("id")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "Session ID required")
		return
	}

	ctx := context.Background()
	sess, err := s.sessionSvc.Get(ctx, session.SessionID(sessionID))
	if err != nil {
		writeError(w, http.StatusNotFound, "Session not found")
		return
	}

	response := SessionResponse{
		ID:        string(sess.ID),
		Title:     sess.Title,
		Directory: sess.Directory,
		CreatedAt: time.Unix(sess.Time.Created, 0),
		UpdatedAt: time.Unix(sess.Time.Updated, 0),
	}

	writeJSON(w, http.StatusOK, response)
}

// handleGetMessages gets messages for a session
func (s *Server) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	sessionID := r.PathValue("id")
	if sessionID == "" {
		writeError(w, http.StatusBadRequest, "Session ID required")
		return
	}

	ctx := context.Background()
	messages, err := s.sessionSvc.Messages(ctx, session.SessionID(sessionID))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]MessageResponse, len(messages))
	for i, msg := range messages {
		content := ""
		parts := make([]map[string]interface{}, 0)

		for _, part := range msg.Parts {
			partMap := map[string]interface{}{
				"id":   string(part.ID),
				"type": string(part.Type),
			}

			if part.Type == session.PartTypeText {
				if tc, ok := part.Content.(session.TextContent); ok {
					content += tc.Text
					partMap["text"] = tc.Text
				}
			}

			parts = append(parts, partMap)
		}

		response[i] = MessageResponse{
			ID:        string(msg.ID),
			SessionID: string(msg.SessionID),
			Role:      string(msg.Role),
			Content:   content,
			Parts:     parts,
			CreatedAt: time.Unix(msg.Time.Created, 0),
		}
	}

	writeJSON(w, http.StatusOK, response)
}

// handlePrompt processes a prompt
func (s *Server) handlePrompt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req PromptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()

	// Create prompt input
	input := session.PromptInput{
		SessionID: session.SessionID(req.SessionID),
		Agent:     req.Agent,
		Parts: []session.PartInput{
			{Type: "text", Text: req.Message},
		},
	}

	// Process prompt (this will block until AI is done)
	result, err := s.promptSvc.Prompt(ctx, input)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return result
	content := ""
	for _, part := range result.Parts {
		if part.Type == session.PartTypeText {
			if tc, ok := part.Content.(session.TextContent); ok {
				content += tc.Text
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message_id": string(result.ID),
		"content":    content,
		"role":       string(result.Role),
	})
}

// handleAgents lists available agents
func (s *Server) handleAgents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ctx := context.Background()
	agents, err := s.agents.List(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]map[string]interface{}, len(agents))
	for i, ag := range agents {
		response[i] = map[string]interface{}{
			"name":        ag.Name,
			"description": ag.Description,
			"mode":        ag.Mode,
		}
	}

	writeJSON(w, http.StatusOK, response)
}

// handleTools lists available tools
func (s *Server) handleTools(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	toolIDs := s.tools.List()
	response := make([]map[string]interface{}, len(toolIDs))

	for i, toolID := range toolIDs {
		t, err := s.tools.Get(toolID)
		if err != nil {
			continue
		}

		response[i] = map[string]interface{}{
			"id":          t.ID(),
			"description": t.Description(),
		}
	}

	writeJSON(w, http.StatusOK, response)
}
