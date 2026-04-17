package collab

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Server handles real-time collaboration
type Server struct {
	sessions map[string]*Session
	mu       sync.RWMutex
}

// Session represents a collaboration session
type Session struct {
	ID      string
	Clients map[string]*Client
	mu      sync.RWMutex
}

// Client represents a connected user
type Client struct {
	ID       string
	Conn     *websocket.Conn
	User     *User
	Cursor   *CursorPosition
	Send     chan []byte
	Session  *Session
}

// User represents a user in the session
type User struct {
	ID    string
	Name  string
	Color string
}

// CursorPosition represents cursor position
type CursorPosition struct {
	File      string
	Line      int
	Character int
}

// Message represents a WebSocket message
type Message struct {
	Type      string         `json:"type"`
	SessionID string         `json:"sessionId"`
	ClientID  string         `json:"clientId"`
	Data      map[string]any `json:"data"`
	Timestamp time.Time      `json:"timestamp"`
}

// NewServer creates a new collaboration server
func NewServer() *Server {
	return &Server{
		sessions: make(map[string]*Session),
	}
}

// GetOrCreateSession gets or creates a session
func (s *Server) GetOrCreateSession(sessionID string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()

	if session, exists := s.sessions[sessionID]; exists {
		return session
	}

	session := &Session{
		ID:      sessionID,
		Clients: make(map[string]*Client),
	}
	s.sessions[sessionID] = session
	return session
}

// AddClient adds a client to a session
func (s *Session) AddClient(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Clients[client.ID] = client
	
	// Notify others of new client
	s.broadcast(Message{
		Type:      "client_joined",
		SessionID: s.ID,
		ClientID:  client.ID,
		Data: map[string]any{
			"user": client.User,
		},
		Timestamp: time.Now(),
	}, client.ID)
}

// RemoveClient removes a client from a session
func (s *Session) RemoveClient(clientID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.Clients, clientID)
	
	// Notify others of client leaving
	s.broadcast(Message{
		Type:      "client_left",
		SessionID: s.ID,
		ClientID:  clientID,
		Timestamp: time.Now(),
	}, clientID)
}

// BroadcastOperation broadcasts an operation to all clients
func (s *Session) BroadcastOperation(op Operation, senderID string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	msg := Message{
		Type:      "operation",
		SessionID: s.ID,
		ClientID:  senderID,
		Data: map[string]any{
			"operation": op,
		},
		Timestamp: time.Now(),
	}

	s.broadcast(msg, senderID)
}

// BroadcastCursor broadcasts cursor position
func (s *Session) BroadcastCursor(cursor *CursorPosition, senderID string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	msg := Message{
		Type:      "cursor",
		SessionID: s.ID,
		ClientID:  senderID,
		Data: map[string]any{
			"cursor": cursor,
		},
		Timestamp: time.Now(),
	}

	s.broadcast(msg, senderID)
}

func (s *Session) broadcast(msg Message, excludeID string) {
	data, _ := json.Marshal(msg)
	
	for id, client := range s.Clients {
		if id != excludeID {
			select {
			case client.Send <- data:
			default:
				// Client not receiving, close
				close(client.Send)
				delete(s.Clients, id)
			}
		}
	}
}

// ReadPump reads messages from WebSocket
func (c *Client) ReadPump() {
	defer func() {
		c.Session.RemoveClient(c.ID)
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		c.handleMessage(msg)
	}
}

// WritePump writes messages to WebSocket
func (c *Client) WritePump() {
	defer c.Conn.Close()

	for message := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			break
		}
	}
}

func (c *Client) handleMessage(msg Message) {
	switch msg.Type {
	case "operation":
		// Handle operation
		if opData, ok := msg.Data["operation"].(map[string]any); ok {
			op := parseOperation(opData)
			c.Session.BroadcastOperation(op, c.ID)
		}
		
	case "cursor":
		// Handle cursor update
		if cursorData, ok := msg.Data["cursor"].(map[string]any); ok {
			cursor := parseCursor(cursorData)
			c.Cursor = cursor
			c.Session.BroadcastCursor(cursor, c.ID)
		}
	}
}

func parseOperation(data map[string]any) Operation {
	op := Operation{}
	if opType, ok := data["type"].(float64); ok {
		op.Type = OperationType(opType)
	}
	if text, ok := data["text"].(string); ok {
		op.Text = text
	}
	if length, ok := data["length"].(float64); ok {
		op.Length = int(length)
	}
	return op
}

func parseCursor(data map[string]any) *CursorPosition {
	cursor := &CursorPosition{}
	if file, ok := data["file"].(string); ok {
		cursor.File = file
	}
	if line, ok := data["line"].(float64); ok {
		cursor.Line = int(line)
	}
	if char, ok := data["character"].(float64); ok {
		cursor.Character = int(char)
	}
	return cursor
}
