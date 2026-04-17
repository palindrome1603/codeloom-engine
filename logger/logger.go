package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

type Logger struct {
	level     Level
	requestID string
	metadata  map[string]interface{}
}

func New(level Level) *Logger {
	return &Logger{
		level:    level,
		metadata: make(map[string]interface{}),
	}
}

func (l *Logger) WithRequestID(id string) *Logger {
	clone := *l
	clone.requestID = id
	return &clone
}

func (l *Logger) WithField(key string, value interface{}) *Logger {
	clone := *l
	clone.metadata = make(map[string]interface{})
	for k, v := range l.metadata {
		clone.metadata[k] = v
	}
	clone.metadata[key] = value
	return &clone
}

func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	clone := *l
	clone.metadata = make(map[string]interface{})
	for k, v := range l.metadata {
		clone.metadata[k] = v
	}
	for k, v := range fields {
		clone.metadata[k] = v
	}
	return &clone
}

func (l *Logger) log(level Level, message string, args ...interface{}) {
	if level < l.level {
		return
	}

	entry := map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"level":     level.String(),
		"message":   fmt.Sprintf(message, args...),
	}

	if l.requestID != "" {
		entry["request_id"] = l.requestID
	}

	for k, v := range l.metadata {
		entry[k] = v
	}

	data, _ := json.Marshal(entry)
	fmt.Fprintln(os.Stderr, string(data))
}

func (l *Logger) Debug(message string, args ...interface{}) {
	l.log(DEBUG, message, args...)
}

func (l *Logger) Info(message string, args ...interface{}) {
	l.log(INFO, message, args...)
}

func (l *Logger) Warn(message string, args ...interface{}) {
	l.log(WARN, message, args...)
}

func (l *Logger) Error(message string, args ...interface{}) {
	l.log(ERROR, message, args...)
}

var Global = New(INFO)

func Debug(message string, args ...interface{}) { Global.Debug(message, args...) }
func Info(message string, args ...interface{})  { Global.Info(message, args...) }
func Warn(message string, args ...interface{})  { Global.Warn(message, args...) }
func Error(message string, args ...interface{}) { Global.Error(message, args...) }
