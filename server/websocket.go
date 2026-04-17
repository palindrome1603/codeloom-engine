package server

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"codeloom-engine/session"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// WSMessage represents a WebSocket message
type WSMessage struct {
	Type    string                 `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

// handleWebSocket handles WebSocket connections
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	fmt.Println("WebSocket client connected")

	// Handle messages from client
	for {
		var msg WSMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Println("WebSocket error:", err)
			}
			break
		}

		// Handle different message types
		switch msg.Type {
		case "prompt":
			s.handleWSPrompt(conn, msg.Payload)

		case "create_session":
			s.handleWSCreateSession(conn, msg.Payload)

		case "list_sessions":
			s.handleWSListSessions(conn)

		case "get_messages":
			s.handleWSGetMessages(conn, msg.Payload)

		default:
			s.sendWSError(conn, "Unknown message type: "+msg.Type)
		}
	}

	fmt.Println("WebSocket client disconnected")
}

// handleWSPrompt handles prompt requests over WebSocket
func (s *Server) handleWSPrompt(conn *websocket.Conn, payload map[string]interface{}) {
	sessionID, ok := payload["session_id"].(string)
	if !ok {
		s.sendWSError(conn, "session_id required")
		return
	}

	message, ok := payload["message"].(string)
	if !ok {
		s.sendWSError(conn, "message required")
		return
	}

	agent := "build"
	if a, ok := payload["agent"].(string); ok {
		agent = a
	}

	// Send processing started event
	s.sendWSMessage(conn, "processing_started", map[string]interface{}{
		"session_id": sessionID,
	})

	// Process prompt in goroutine to allow streaming
	go func() {
		ctx := context.Background()

		input := session.PromptInput{
			SessionID: session.SessionID(sessionID),
			Agent:     agent,
			Parts: []session.PartInput{
				{Type: "text", Text: message},
			},
		}

		result, err := s.promptSvc.Prompt(ctx, input)
		if err != nil {
			s.sendWSError(conn, err.Error())
			return
		}

		// Extract content
		content := ""
		for _, part := range result.Parts {
			if part.Type == session.PartTypeText {
				if tc, ok := part.Content.(session.TextContent); ok {
					content += tc.Text
				}
			}
		}

		// Send result
		s.sendWSMessage(conn, "prompt_result", map[string]interface{}{
			"message_id": string(result.ID),
			"content":    content,
			"role":       string(result.Role),
		})

		s.sendWSMessage(conn, "processing_complete", map[string]interface{}{
			"session_id": sessionID,
		})
	}()
}

// handleWSCreateSession handles session creation
func (s *Server) handleWSCreateSession(conn *websocket.Conn, payload map[string]interface{}) {
	title, _ := payload["title"].(string)
	directory, _ := payload["directory"].(string)
	projectID, _ := payload["project_id"].(string)

	ctx := context.Background()
	sess, err := s.sessionSvc.Create(ctx, session.CreateInput{
		Title:     title,
		Directory: directory,
		ProjectID: session.ProjectID(projectID),
	})
	if err != nil {
		s.sendWSError(conn, err.Error())
		return
	}

	s.sendWSMessage(conn, "session_created", map[string]interface{}{
		"id":        string(sess.ID),
		"title":     sess.Title,
		"directory": sess.Directory,
	})
}

// handleWSListSessions lists all sessions
func (s *Server) handleWSListSessions(conn *websocket.Conn) {
	ctx := context.Background()
	sessions, err := s.sessionSvc.List(ctx, session.ListInput{Limit: 100})
	if err != nil {
		s.sendWSError(conn, err.Error())
		return
	}

	sessionsData := make([]map[string]interface{}, len(sessions))
	for i, sess := range sessions {
		sessionsData[i] = map[string]interface{}{
			"id":        string(sess.ID),
			"title":     sess.Title,
			"directory": sess.Directory,
		}
	}

	s.sendWSMessage(conn, "sessions_list", map[string]interface{}{
		"sessions": sessionsData,
	})
}

// handleWSGetMessages gets messages for a session
func (s *Server) handleWSGetMessages(conn *websocket.Conn, payload map[string]interface{}) {
	sessionID, ok := payload["session_id"].(string)
	if !ok {
		s.sendWSError(conn, "session_id required")
		return
	}

	ctx := context.Background()
	messages, err := s.sessionSvc.Messages(ctx, session.SessionID(sessionID))
	if err != nil {
		s.sendWSError(conn, err.Error())
		return
	}

	messagesData := make([]map[string]interface{}, len(messages))
	for i, msg := range messages {
		content := ""
		for _, part := range msg.Parts {
			if part.Type == session.PartTypeText {
				if tc, ok := part.Content.(session.TextContent); ok {
					content += tc.Text
				}
			}
		}

		messagesData[i] = map[string]interface{}{
			"id":      string(msg.ID),
			"role":    string(msg.Role),
			"content": content,
		}
	}

	s.sendWSMessage(conn, "messages", map[string]interface{}{
		"session_id": sessionID,
		"messages":   messagesData,
	})
}

var wsMutex sync.Mutex

// sendWSMessage sends a WebSocket message
func (s *Server) sendWSMessage(conn *websocket.Conn, msgType string, payload map[string]interface{}) {
	wsMutex.Lock()
	defer wsMutex.Unlock()

	msg := WSMessage{
		Type:    msgType,
		Payload: payload,
	}
	conn.WriteJSON(msg)
}

// sendWSError sends an error message
func (s *Server) sendWSError(conn *websocket.Conn, message string) {
	s.sendWSMessage(conn, "error", map[string]interface{}{
		"message": message,
	})
}
