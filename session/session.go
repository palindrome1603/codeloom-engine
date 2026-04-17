package session

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"codeloom-engine/permission"
	"codeloom-engine/provider"
	"codeloom-engine/storage"
	"codeloom-engine/tool"
)

// Session represents a conversation session
type Session struct {
	ID          SessionID
	Slug        string
	ProjectID   ProjectID
	WorkspaceID *WorkspaceID
	ParentID    *SessionID
	Title       string
	Directory   string
	Version     string
	Permission  *permission.Ruleset
	Summary     *SessionSummary
	Share       *ShareInfo
	Revert      *RevertInfo
	Time        SessionTime
}

// SessionTime contains session timestamps
type SessionTime struct {
	Created    int64
	Updated    int64
	Compacting *int64
	Archived   *int64
}

// SessionSummary contains summary of changes in a session
type SessionSummary struct {
	Additions int
	Deletions int
	Files     int
	Diffs     []FileDiff
}

// FileDiff represents a file diff
type FileDiff struct {
	Path      string
	Additions int
	Deletions int
}

// ShareInfo contains sharing information
type ShareInfo struct {
	URL string
}

// RevertInfo contains revert point information
type RevertInfo struct {
	MessageID MessageID
	PartID    *PartID
	Snapshot  *string
	Diff      *string
}

// Service defines the session service interface
type Service interface {
	// Create creates a new session
	Create(ctx context.Context, input CreateInput) (*Session, error)

	// Get retrieves a session by ID
	Get(ctx context.Context, id SessionID) (*Session, error)

	// List returns sessions matching criteria
	List(ctx context.Context, input ListInput) ([]Session, error)

	// Update updates a session
	Update(ctx context.Context, input UpdateInput) error

	// Delete deletes a session
	Delete(ctx context.Context, id SessionID) error

	// AddMessage adds a message to a session
	AddMessage(ctx context.Context, input AddMessageInput) (*Message, error)

	// Messages returns all messages in a session
	Messages(ctx context.Context, sessionID SessionID) ([]Message, error)

	// Process processes a session with AI (the core!)
	Process(ctx context.Context, input ProcessInput) error
}

// CreateInput is input for creating a session
type CreateInput struct {
	ProjectID   ProjectID
	WorkspaceID *WorkspaceID
	ParentID    *SessionID
	Title       string
	Directory   string
	Version     string
}

// ListInput is input for listing sessions
type ListInput struct {
	ProjectID   *ProjectID
	WorkspaceID *WorkspaceID
	Limit       int
	Offset      int
}

// UpdateInput is input for updating a session
type UpdateInput struct {
	ID      SessionID
	Title   *string
	Summary *SessionSummary
}

// AddMessageInput is input for adding a message
type AddMessageInput struct {
	SessionID SessionID
	Role      MessageRole
	Content   string
}

// ProcessInput is input for processing a session
type ProcessInput struct {
	SessionID SessionID
	MessageID *MessageID
	AgentName string
	Model     string
}

// service implements the Service interface
type service struct {
	db       *storage.Database
	provider provider.Provider
	tools    tool.Registry
}

// NewService creates a new session service
func NewService(db *storage.Database, prov provider.Provider, tools tool.Registry) Service {
	return &service{
		db:       db,
		provider: prov,
		tools:    tools,
	}
}

// Create creates a new session
func (s *service) Create(ctx context.Context, input CreateInput) (*Session, error) {
	now := storage.Now()

	// Generate ID with nanosecond precision to avoid collisions
	id := MakeSessionID("session_" + time.Now().Format("20060102150405") + fmt.Sprintf("%09d", time.Now().Nanosecond()))

	// Generate slug (TODO: use proper slug generator)
	slug := input.Title

	session := &Session{
		ID:          id,
		Slug:        slug,
		ProjectID:   input.ProjectID,
		WorkspaceID: input.WorkspaceID,
		ParentID:    input.ParentID,
		Title:       input.Title,
		Directory:   input.Directory,
		Version:     input.Version,
		Time: SessionTime{
			Created: now,
			Updated: now,
		},
	}

	// Save to database
	row := s.toRow(session)
	if err := s.db.InsertSession(row); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

// Get retrieves a session by ID
func (s *service) Get(ctx context.Context, id SessionID) (*Session, error) {
	row, err := s.db.GetSession(string(id))
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return s.fromRow(*row)
}

// List returns sessions matching criteria
func (s *service) List(ctx context.Context, input ListInput) ([]Session, error) {
	var projectID *string
	if input.ProjectID != nil {
		val := string(*input.ProjectID)
		projectID = &val
	}

	limit := input.Limit
	if limit == 0 {
		limit = 50 // Default limit
	}

	rows, err := s.db.ListSessions(projectID, limit, input.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}

	sessions := make([]Session, 0, len(rows))
	for _, row := range rows {
		sess, err := s.fromRow(row)
		if err != nil {
			return nil, fmt.Errorf("failed to parse session: %w", err)
		}
		sessions = append(sessions, *sess)
	}

	return sessions, nil
}

// Update updates a session
func (s *service) Update(ctx context.Context, input UpdateInput) error {
	// Get existing session
	row, err := s.db.GetSession(string(input.ID))
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// Update fields
	if input.Title != nil {
		row.Title = *input.Title
	}

	if input.Summary != nil {
		row.SummaryAdditions = &input.Summary.Additions
		row.SummaryDeletions = &input.Summary.Deletions
		row.SummaryFiles = &input.Summary.Files
	}

	row.TimeUpdated = storage.Now()

	// Save
	if err := s.db.UpdateSession(*row); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

// Delete deletes a session
func (s *service) Delete(ctx context.Context, id SessionID) error {
	if err := s.db.DeleteSession(string(id)); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

// AddMessage adds a message to a session
func (s *service) AddMessage(ctx context.Context, input AddMessageInput) (*Message, error) {
	now := storage.Now()

	// Generate IDs (TODO: use proper ID generator)
	messageID := MakeMessageID("message_" + time.Now().Format("20060102150405"))
	partID := MakePartID("part_" + time.Now().Format("20060102150405"))

	// Save message
	messageRow := storage.MessageRow{
		ID:          string(messageID),
		SessionID:   string(input.SessionID),
		Role:        string(input.Role),
		TimeCreated: now,
		TimeUpdated: now,
	}

	if err := s.db.InsertMessage(messageRow); err != nil {
		return nil, fmt.Errorf("failed to insert message: %w", err)
	}

	// Create text part
	textContent := TextContent{Text: input.Content}
	contentJSON, _ := json.Marshal(textContent)

	partRow := storage.PartRow{
		ID:          string(partID),
		SessionID:   string(input.SessionID),
		MessageID:   string(messageID),
		Type:        string(PartTypeText),
		Content:     string(contentJSON),
		TimeCreated: now,
	}

	if err := s.db.InsertPart(partRow); err != nil {
		return nil, fmt.Errorf("failed to insert part: %w", err)
	}

	// Build message object
	message := &Message{
		ID:        messageID,
		SessionID: input.SessionID,
		Role:      input.Role,
		Parts: []Part{
			{
				ID:        partID,
				SessionID: input.SessionID,
				MessageID: messageID,
				Type:      PartTypeText,
				Content:   textContent,
				Time: PartTime{
					Created: now,
				},
			},
		},
		Time: MessageTime{
			Created: now,
			Updated: now,
		},
	}

	return message, nil
}

// Messages returns all messages in a session
func (s *service) Messages(ctx context.Context, sessionID SessionID) ([]Message, error) {
	// Get all messages
	messageRows, err := s.db.GetMessages(string(sessionID))
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}

	messages := make([]Message, 0, len(messageRows))

	for _, msgRow := range messageRows {
		// Get parts for this message
		partRows, err := s.db.GetParts(msgRow.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get parts: %w", err)
		}

		// Convert parts
		parts := make([]Part, 0, len(partRows))
		for _, partRow := range partRows {
			part, err := s.parsePart(partRow)
			if err != nil {
				return nil, fmt.Errorf("failed to parse part: %w", err)
			}
			parts = append(parts, *part)
		}

		// Build message
		message := Message{
			ID:        MessageID(msgRow.ID),
			SessionID: SessionID(msgRow.SessionID),
			Role:      MessageRole(msgRow.Role),
			Parts:     parts,
			Time: MessageTime{
				Created: msgRow.TimeCreated,
				Updated: msgRow.TimeUpdated,
			},
		}

		messages = append(messages, message)
	}

	return messages, nil
}

// parsePart parses a part row into a Part
func (s *service) parsePart(row storage.PartRow) (*Part, error) {
	part := &Part{
		ID:        PartID(row.ID),
		SessionID: SessionID(row.SessionID),
		MessageID: MessageID(row.MessageID),
		Type:      PartType(row.Type),
		Time: PartTime{
			Created: row.TimeCreated,
		},
	}

	// Parse content based on type
	switch PartType(row.Type) {
	case PartTypeText:
		var content TextContent
		if err := json.Unmarshal([]byte(row.Content), &content); err != nil {
			return nil, err
		}
		part.Content = content

	case PartTypeToolCall:
		var content ToolCallContent
		if err := json.Unmarshal([]byte(row.Content), &content); err != nil {
			return nil, err
		}
		part.Content = content

	case PartTypeToolResult:
		var content ToolResultContent
		if err := json.Unmarshal([]byte(row.Content), &content); err != nil {
			return nil, err
		}
		part.Content = content

	case PartTypeThinking:
		var content ThinkingContent
		if err := json.Unmarshal([]byte(row.Content), &content); err != nil {
			return nil, err
		}
		part.Content = content

	default:
		// Unknown type - store as raw string
		part.Content = row.Content
	}

	return part, nil
}

// toProviderMessages converts session messages to provider messages
func (s *service) toProviderMessages(messages []Message) []provider.Message {
	provMsgs := make([]provider.Message, 0, len(messages))

	for _, msg := range messages {
		// Collect all text parts
		var textParts []string
		for _, part := range msg.Parts {
			if part.Type == PartTypeText {
				if content, ok := part.Content.(TextContent); ok {
					textParts = append(textParts, content.Text)
				}
			}
		}

		if len(textParts) > 0 {
			provMsgs = append(provMsgs, provider.Message{
				Role: string(msg.Role),
				Content: []provider.MessagePart{
					{
						Type: "text",
						Text: strings.Join(textParts, "\n"),
					},
				},
			})
		}
	}

	return provMsgs
}

// getToolSchemas gets tool schemas for the AI
func (s *service) getToolSchemas() []provider.ToolSchema {
	tools := s.tools.List()
	schemas := make([]provider.ToolSchema, 0, len(tools))

	for _, toolID := range tools {
		tool, err := s.tools.Get(toolID)
		if err != nil {
			continue
		}

		schemas = append(schemas, provider.ToolSchema{
			Name:        tool.ID(),
			Description: tool.Description(),
			Parameters:  tool.Parameters(),
		})
	}

	return schemas
}

// executeTool executes a tool call
func (s *service) executeTool(ctx context.Context, call *provider.ToolCall, sessionID SessionID, messageID MessageID) (string, error) {
	// Get tool
	t, err := s.tools.Get(call.Name)
	if err != nil {
		return "", fmt.Errorf("tool not found: %s", call.Name)
	}

	// Create tool context
	toolCtx := tool.NewContext(string(sessionID), string(messageID), call.ID)
	toolCtx.Ask = func(permission, pattern string) error {
		// TODO: Implement permission checking
		return nil
	}
	toolCtx.SetMetadata = func(title string, metadata map[string]any) {
		// TODO: Store metadata
	}

	// Execute tool
	result, err := t.Execute(ctx, call.Arguments, toolCtx)
	if err != nil {
		return "", err
	}

	return result.Output, nil
}

// savePart saves a part to the database
func (s *service) savePart(sessionID SessionID, messageID MessageID, partType PartType, content any) error {
	partID := MakePartID(fmt.Sprintf("part_%d", time.Now().UnixNano()))

	contentJSON, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("failed to marshal content: %w", err)
	}

	return s.db.InsertPart(storage.PartRow{
		ID:          string(partID),
		SessionID:   string(sessionID),
		MessageID:   string(messageID),
		Type:        string(partType),
		Content:     string(contentJSON),
		TimeCreated: storage.Now(),
	})
}

// Process processes a session with AI
func (s *service) Process(ctx context.Context, input ProcessInput) error {
	// 1. Load session history
	messages, err := s.Messages(ctx, input.SessionID)
	if err != nil {
		return fmt.Errorf("failed to load messages: %w", err)
	}

	// 2. Convert to provider messages
	providerMsgs := s.toProviderMessages(messages)

	// 3. Get tool schemas
	toolSchemas := s.getToolSchemas()

	// 4. Create completion request
	req := &provider.CompletionRequest{
		Model:    "gpt-5.4", // TODO: Get from agent config
		Messages: providerMsgs,
		Tools:    toolSchemas,
	}

	// 5. Stream response from AI
	stream, err := s.provider.CreateCompletion(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to create completion: %w", err)
	}
	defer stream.Close()

	// 6. Create AI message to store parts
	aiMessageID := MakeMessageID(fmt.Sprintf("message_%d", time.Now().UnixNano()))
	if err := s.db.InsertMessage(storage.MessageRow{
		ID:          string(aiMessageID),
		SessionID:   string(input.SessionID),
		Role:        string(RoleAssistant),
		TimeCreated: storage.Now(),
		TimeUpdated: storage.Now(),
	}); err != nil {
		return fmt.Errorf("failed to create AI message: %w", err)
	}

	// 7. Process stream
	var textBuffer string
	for {
		chunk, err := stream.Next()
		if err != nil {
			if provider.IsEOF(err) {
				break
			}
			return fmt.Errorf("stream error: %w", err)
		}

		switch chunk.Type {
		case provider.ChunkTypeText:
			textBuffer += chunk.Text

		case provider.ChunkTypeToolCall:
			// Save text part if any
			if textBuffer != "" {
				s.savePart(input.SessionID, aiMessageID, PartTypeText, TextContent{Text: textBuffer})
				textBuffer = ""
			}

			// Execute tool
			toolResult, err := s.executeTool(ctx, chunk.ToolCall, input.SessionID, aiMessageID)
			if err != nil {
				// Save error as tool result
				s.savePart(input.SessionID, aiMessageID, PartTypeToolResult, ToolResultContent{
					CallID:  chunk.ToolCall.ID,
					Content: fmt.Sprintf("Error: %v", err),
					IsError: true,
				})
			} else {
				// Save successful tool result
				s.savePart(input.SessionID, aiMessageID, PartTypeToolResult, ToolResultContent{
					CallID:  chunk.ToolCall.ID,
					Content: toolResult,
					IsError: false,
				})
			}

		case provider.ChunkTypeDone:
			// Save final text if any
			if textBuffer != "" {
				s.savePart(input.SessionID, aiMessageID, PartTypeText, TextContent{Text: textBuffer})
			}
		}
	}

	return nil
}

// toRow converts a Session to a database row
func (s *service) toRow(sess *Session) storage.SessionRow {
	var workspaceID *string
	if sess.WorkspaceID != nil {
		val := string(*sess.WorkspaceID)
		workspaceID = &val
	}

	var parentID *string
	if sess.ParentID != nil {
		val := string(*sess.ParentID)
		parentID = &val
	}

	var permission *string
	if sess.Permission != nil {
		data, _ := json.Marshal(sess.Permission)
		val := string(data)
		permission = &val
	}

	var summaryAdditions, summaryDeletions, summaryFiles *int
	var summaryDiffs *string
	if sess.Summary != nil {
		summaryAdditions = &sess.Summary.Additions
		summaryDeletions = &sess.Summary.Deletions
		summaryFiles = &sess.Summary.Files
		if len(sess.Summary.Diffs) > 0 {
			data, _ := json.Marshal(sess.Summary.Diffs)
			val := string(data)
			summaryDiffs = &val
		}
	}

	return storage.SessionRow{
		ID:               string(sess.ID),
		ProjectID:        string(sess.ProjectID),
		WorkspaceID:      workspaceID,
		ParentID:         parentID,
		Slug:             sess.Slug,
		Directory:        sess.Directory,
		Title:            sess.Title,
		Version:          sess.Version,
		Permission:       permission,
		SummaryAdditions: summaryAdditions,
		SummaryDeletions: summaryDeletions,
		SummaryFiles:     summaryFiles,
		SummaryDiffs:     summaryDiffs,
		TimeCreated:      sess.Time.Created,
		TimeUpdated:      sess.Time.Updated,
		TimeCompacting:   sess.Time.Compacting,
		TimeArchived:     sess.Time.Archived,
	}
}

// fromRow converts a database row to a Session
func (s *service) fromRow(row storage.SessionRow) (*Session, error) {
	var workspaceID *WorkspaceID
	if row.WorkspaceID != nil {
		val := WorkspaceID(*row.WorkspaceID)
		workspaceID = &val
	}

	var parentID *SessionID
	if row.ParentID != nil {
		val := SessionID(*row.ParentID)
		parentID = &val
	}

	var perm *permission.Ruleset
	if row.Permission != nil {
		var rules permission.Ruleset
		if err := json.Unmarshal([]byte(*row.Permission), &rules); err == nil {
			perm = &rules
		}
	}

	var summary *SessionSummary
	if row.SummaryAdditions != nil && row.SummaryDeletions != nil && row.SummaryFiles != nil {
		summary = &SessionSummary{
			Additions: *row.SummaryAdditions,
			Deletions: *row.SummaryDeletions,
			Files:     *row.SummaryFiles,
		}
		if row.SummaryDiffs != nil {
			var diffs []FileDiff
			if err := json.Unmarshal([]byte(*row.SummaryDiffs), &diffs); err == nil {
				summary.Diffs = diffs
			}
		}
	}

	return &Session{
		ID:          SessionID(row.ID),
		Slug:        row.Slug,
		ProjectID:   ProjectID(row.ProjectID),
		WorkspaceID: workspaceID,
		ParentID:    parentID,
		Title:       row.Title,
		Directory:   row.Directory,
		Version:     row.Version,
		Permission:  perm,
		Summary:     summary,
		Time: SessionTime{
			Created:    row.TimeCreated,
			Updated:    row.TimeUpdated,
			Compacting: row.TimeCompacting,
			Archived:   row.TimeArchived,
		},
	}, nil
}
