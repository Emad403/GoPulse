package logging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	"golang-load-tester/internal/errors"
)

// LogLevel represents the severity level of a log entry
type LogLevel string

const (
	LevelDebug LogLevel = "DEBUG"
	LevelInfo  LogLevel = "INFO"
	LevelWarn  LogLevel = "WARN"
	LevelError LogLevel = "ERROR"
	LevelFatal LogLevel = "FATAL"
)

// LogEntry represents a structured log entry
type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     LogLevel               `json:"level"`
	Component string                 `json:"component"`
	Message   string                 `json:"message"`
	Error     *errors.AppError       `json:"error,omitempty"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	Caller    string                 `json:"caller,omitempty"`
	TraceID   string                 `json:"traceId,omitempty"`
}

// Logger provides structured logging capabilities
type Logger struct {
	component string
	level     LogLevel
	output    *log.Logger
	fields    map[string]interface{}
}

// NewLogger creates a new logger for the specified component
func NewLogger(component string) *Logger {
	return &Logger{
		component: component,
		level:     LevelInfo,
		output:    log.New(os.Stdout, "", 0),
		fields:    make(map[string]interface{}),
	}
}

// SetLevel sets the minimum log level
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

// WithField adds a field to the logger context
func (l *Logger) WithField(key string, value interface{}) *Logger {
	newLogger := &Logger{
		component: l.component,
		level:     l.level,
		output:    l.output,
		fields:    make(map[string]interface{}),
	}

	// Copy existing fields
	for k, v := range l.fields {
		newLogger.fields[k] = v
	}

	// Add new field
	newLogger.fields[key] = value
	return newLogger
}

// WithFields adds multiple fields to the logger context
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	newLogger := &Logger{
		component: l.component,
		level:     l.level,
		output:    l.output,
		fields:    make(map[string]interface{}),
	}

	// Copy existing fields
	for k, v := range l.fields {
		newLogger.fields[k] = v
	}

	// Add new fields
	for k, v := range fields {
		newLogger.fields[k] = v
	}

	return newLogger
}

// WithError adds an AppError to the logger context
func (l *Logger) WithError(err *errors.AppError) *Logger {
	return l.WithField("error", err)
}

// WithContext extracts trace ID from context if available
func (l *Logger) WithContext(ctx context.Context) *Logger {
	if traceID := getTraceIDFromContext(ctx); traceID != "" {
		return l.WithField("traceId", traceID)
	}
	return l
}

// Debug logs a debug message
func (l *Logger) Debug(message string) {
	l.log(LevelDebug, message, nil)
}

// Debugf logs a formatted debug message
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.log(LevelDebug, fmt.Sprintf(format, args...), nil)
}

// Info logs an info message
func (l *Logger) Info(message string) {
	l.log(LevelInfo, message, nil)
}

// Infof logs a formatted info message
func (l *Logger) Infof(format string, args ...interface{}) {
	l.log(LevelInfo, fmt.Sprintf(format, args...), nil)
}

// Warn logs a warning message
func (l *Logger) Warn(message string) {
	l.log(LevelWarn, message, nil)
}

// Warnf logs a formatted warning message
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.log(LevelWarn, fmt.Sprintf(format, args...), nil)
}

// Error logs an error message
func (l *Logger) Error(message string) {
	l.log(LevelError, message, nil)
}

// Errorf logs a formatted error message
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.log(LevelError, fmt.Sprintf(format, args...), nil)
}

// ErrorWithAppError logs an AppError
func (l *Logger) ErrorWithAppError(appErr *errors.AppError) {
	l.log(LevelError, appErr.Message, appErr)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(message string) {
	l.log(LevelFatal, message, nil)
	os.Exit(1)
}

// Fatalf logs a formatted fatal message and exits
func (l *Logger) Fatalf(format string, args ...interface{}) {
	l.log(LevelFatal, fmt.Sprintf(format, args...), nil)
	os.Exit(1)
}

// log is the internal logging method
func (l *Logger) log(level LogLevel, message string, appErr *errors.AppError) {
	if !l.shouldLog(level) {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Component: l.component,
		Message:   message,
		Error:     appErr,
		Fields:    l.fields,
		Caller:    l.getCaller(),
	}

	// Extract trace ID from fields if present
	if traceID, ok := l.fields["traceId"].(string); ok {
		entry.TraceID = traceID
	}

	// Format and output the log entry
	output := l.formatLogEntry(entry)
	l.output.Println(output)
}

// shouldLog determines if a message should be logged based on the current level
func (l *Logger) shouldLog(level LogLevel) bool {
	levels := map[LogLevel]int{
		LevelDebug: 0,
		LevelInfo:  1,
		LevelWarn:  2,
		LevelError: 3,
		LevelFatal: 4,
	}

	return levels[level] >= levels[l.level]
}

// formatLogEntry formats a log entry as JSON
func (l *Logger) formatLogEntry(entry LogEntry) string {
	jsonBytes, err := json.Marshal(entry)
	if err != nil {
		// Fallback to simple format if JSON marshaling fails
		return fmt.Sprintf("[%s] %s %s: %s",
			entry.Timestamp.Format(time.RFC3339),
			entry.Level,
			entry.Component,
			entry.Message)
	}
	return string(jsonBytes)
}

// getCaller returns information about the calling function
func (l *Logger) getCaller() string {
	// Skip 3 frames: getCaller, log, and the public method (Debug, Info, etc.)
	_, file, line, ok := runtime.Caller(3)
	if !ok {
		return "unknown"
	}

	// Extract just the filename from the full path
	parts := strings.Split(file, "/")
	filename := parts[len(parts)-1]

	return fmt.Sprintf("%s:%d", filename, line)
}

// getTraceIDFromContext extracts trace ID from context
// This is a placeholder - in a real implementation, you might use OpenTelemetry or similar
func getTraceIDFromContext(ctx context.Context) string {
	if traceID := ctx.Value("traceId"); traceID != nil {
		if id, ok := traceID.(string); ok {
			return id
		}
	}
	return ""
}

// Global logger instance
var globalLogger = NewLogger("app")

// SetGlobalLevel sets the global log level
func SetGlobalLevel(level LogLevel) {
	globalLogger.SetLevel(level)
}

// Global logging functions for convenience

// Debug logs a debug message using the global logger
func Debug(message string) {
	globalLogger.Debug(message)
}

// Debugf logs a formatted debug message using the global logger
func Debugf(format string, args ...interface{}) {
	globalLogger.Debugf(format, args...)
}

// Info logs an info message using the global logger
func Info(message string) {
	globalLogger.Info(message)
}

// Infof logs a formatted info message using the global logger
func Infof(format string, args ...interface{}) {
	globalLogger.Infof(format, args...)
}

// Warn logs a warning message using the global logger
func Warn(message string) {
	globalLogger.Warn(message)
}

// Warnf logs a formatted warning message using the global logger
func Warnf(format string, args ...interface{}) {
	globalLogger.Warnf(format, args...)
}

// Error logs an error message using the global logger
func Error(message string) {
	globalLogger.Error(message)
}

// Errorf logs a formatted error message using the global logger
func Errorf(format string, args ...interface{}) {
	globalLogger.Errorf(format, args...)
}

// ErrorWithAppError logs an AppError using the global logger
func ErrorWithAppError(appErr *errors.AppError) {
	globalLogger.ErrorWithAppError(appErr)
}

// Fatal logs a fatal message using the global logger and exits
func Fatal(message string) {
	globalLogger.Fatal(message)
}

// Fatalf logs a formatted fatal message using the global logger and exits
func Fatalf(format string, args ...interface{}) {
	globalLogger.Fatalf(format, args...)
}
