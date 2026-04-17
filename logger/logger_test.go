package logger

import (
	"testing"
)

func TestNewLogger(t *testing.T) {
	logger := New(INFO)
	if logger == nil {
		t.Fatal("Expected logger to be created")
	}
	if logger.level != INFO {
		t.Errorf("Expected level INFO, got %v", logger.level)
	}
}

func TestLoggerWithRequestID(t *testing.T) {
	logger := New(INFO)
	loggerWithID := logger.WithRequestID("test-123")
	
	if loggerWithID.requestID != "test-123" {
		t.Errorf("Expected request ID 'test-123', got '%s'", loggerWithID.requestID)
	}
}

func TestLoggerWithField(t *testing.T) {
	logger := New(INFO)
	loggerWithField := logger.WithField("user", "test-user")
	
	if val, ok := loggerWithField.metadata["user"]; !ok || val != "test-user" {
		t.Error("Expected user field to be set")
	}
}

func TestLoggerWithFields(t *testing.T) {
	logger := New(INFO)
	fields := map[string]interface{}{
		"user":    "test-user",
		"session": "session-123",
	}
	loggerWithFields := logger.WithFields(fields)
	
	if val, ok := loggerWithFields.metadata["user"]; !ok || val != "test-user" {
		t.Error("Expected user field to be set")
	}
	if val, ok := loggerWithFields.metadata["session"]; !ok || val != "session-123" {
		t.Error("Expected session field to be set")
	}
}

func TestLogLevels(t *testing.T) {
	tests := []struct {
		name     string
		level    Level
		logLevel Level
		logged   bool
	}{
		{"Debug at DEBUG", DEBUG, DEBUG, true},
		{"Debug at INFO", DEBUG, INFO, false},
		{"Info at DEBUG", INFO, DEBUG, true},
		{"Info at INFO", INFO, INFO, true},
		{"Info at WARN", INFO, WARN, false},
		{"Error at INFO", ERROR, INFO, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := New(tt.level)
			// Just ensure no panic - actual output testing would need capturing stderr
			switch tt.logLevel {
			case DEBUG:
				logger.Debug("test message")
			case INFO:
				logger.Info("test message")
			case WARN:
				logger.Warn("test message")
			case ERROR:
				logger.Error("test message")
			}
		})
	}
}

func TestLevelString(t *testing.T) {
	tests := []struct {
		level    Level
		expected string
	}{
		{DEBUG, "DEBUG"},
		{INFO, "INFO"},
		{WARN, "WARN"},
		{ERROR, "ERROR"},
	}

	for _, tt := range tests {
		if got := tt.level.String(); got != tt.expected {
			t.Errorf("Level.String() = %v, want %v", got, tt.expected)
		}
	}
}
