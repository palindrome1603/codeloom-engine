package session

// MessageRole represents who sent the message
type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleSystem    MessageRole = "system"
)

// PartType represents the type of message part
type PartType string

const (
	PartTypeText       PartType = "text"
	PartTypeToolCall   PartType = "tool-call"
	PartTypeToolResult PartType = "tool-result"
	PartTypeThinking   PartType = "thinking"
	PartTypeImage      PartType = "image"
)

// Message represents a single message in a session
type Message struct {
	ID        MessageID
	SessionID SessionID
	Role      MessageRole
	Parts     []Part
	Time      MessageTime
}

// MessageTime contains message timestamps
type MessageTime struct {
	Created int64
	Updated int64
}

// Part represents a piece of a message
type Part struct {
	ID        PartID
	SessionID SessionID
	MessageID MessageID
	Type      PartType
	Content   any
	Time      PartTime
}

// PartTime contains part timestamps
type PartTime struct {
	Created int64
}

// TextContent represents text content
type TextContent struct {
	Text string
}

// ToolCallContent represents a tool call
type ToolCallContent struct {
	ToolName  string
	CallID    string
	Arguments map[string]any
}

// ToolResultContent represents a tool result
type ToolResultContent struct {
	CallID  string
	Content any
	IsError bool
}

// ThinkingContent represents AI thinking/reasoning
type ThinkingContent struct {
	Thinking string
}

// ImageContent represents image data
type ImageContent struct {
	URL      string
	MimeType string
	Data     []byte
}
