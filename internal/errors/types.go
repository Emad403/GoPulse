package errors

import (
	"fmt"
	"net/http"
	"time"
)

// ErrorType represents different categories of errors in the application
type ErrorType string

const (
	// Configuration errors
	ErrorTypeValidation    ErrorType = "validation"
	ErrorTypeConfiguration ErrorType = "configuration"

	// Runtime errors
	ErrorTypeNetwork     ErrorType = "network"
	ErrorTypeTimeout     ErrorType = "timeout"
	ErrorTypeExecution   ErrorType = "execution"
	ErrorTypeCompilation ErrorType = "compilation"

	// System errors
	ErrorTypeResource ErrorType = "resource"
	ErrorTypeInternal ErrorType = "internal"
	ErrorTypeAuth     ErrorType = "auth"

	// Test execution errors
	ErrorTypeTestRunning ErrorType = "test_running"
	ErrorTypeTestStopped ErrorType = "test_stopped"
)

// ErrorSeverity represents the severity level of an error
type ErrorSeverity string

const (
	SeverityLow      ErrorSeverity = "low"
	SeverityMedium   ErrorSeverity = "medium"
	SeverityHigh     ErrorSeverity = "high"
	SeverityCritical ErrorSeverity = "critical"
)

// AppError represents a structured application error
type AppError struct {
	Type        ErrorType     `json:"type"`
	Severity    ErrorSeverity `json:"severity"`
	Code        string        `json:"code"`
	Message     string        `json:"message"`
	Details     string        `json:"details,omitempty"`
	Cause       error         `json:"-"`
	Timestamp   time.Time     `json:"timestamp"`
	Component   string        `json:"component"`
	Operation   string        `json:"operation,omitempty"`
	Recoverable bool          `json:"recoverable"`
	HTTPStatus  int           `json:"httpStatus"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("[%s:%s] %s: %s", e.Component, e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("[%s:%s] %s", e.Component, e.Code, e.Message)
}

// Unwrap returns the underlying cause error
func (e *AppError) Unwrap() error {
	return e.Cause
}

// IsRecoverable returns whether the error allows for graceful degradation
func (e *AppError) IsRecoverable() bool {
	return e.Recoverable
}

// GetHTTPStatus returns the appropriate HTTP status code for the error
func (e *AppError) GetHTTPStatus() int {
	if e.HTTPStatus > 0 {
		return e.HTTPStatus
	}

	// Default status codes based on error type
	switch e.Type {
	case ErrorTypeValidation, ErrorTypeConfiguration:
		return http.StatusBadRequest
	case ErrorTypeAuth:
		return http.StatusUnauthorized
	case ErrorTypeResource:
		return http.StatusConflict
	case ErrorTypeNetwork, ErrorTypeTimeout:
		return http.StatusServiceUnavailable
	case ErrorTypeTestRunning:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// ErrorBuilder helps construct AppError instances
type ErrorBuilder struct {
	error *AppError
}

// NewError creates a new ErrorBuilder
func NewError(errorType ErrorType, component, code, message string) *ErrorBuilder {
	return &ErrorBuilder{
		error: &AppError{
			Type:        errorType,
			Code:        code,
			Message:     message,
			Component:   component,
			Timestamp:   time.Now(),
			Recoverable: false,
			HTTPStatus:  0,
		},
	}
}

// WithSeverity sets the error severity
func (b *ErrorBuilder) WithSeverity(severity ErrorSeverity) *ErrorBuilder {
	b.error.Severity = severity
	return b
}

// WithDetails adds additional details to the error
func (b *ErrorBuilder) WithDetails(details string) *ErrorBuilder {
	b.error.Details = details
	return b
}

// WithCause sets the underlying cause error
func (b *ErrorBuilder) WithCause(cause error) *ErrorBuilder {
	b.error.Cause = cause
	return b
}

// WithOperation sets the operation that caused the error
func (b *ErrorBuilder) WithOperation(operation string) *ErrorBuilder {
	b.error.Operation = operation
	return b
}

// WithRecoverable marks the error as recoverable
func (b *ErrorBuilder) WithRecoverable(recoverable bool) *ErrorBuilder {
	b.error.Recoverable = recoverable
	return b
}

// WithHTTPStatus sets a custom HTTP status code
func (b *ErrorBuilder) WithHTTPStatus(status int) *ErrorBuilder {
	b.error.HTTPStatus = status
	return b
}

// Build returns the constructed AppError
func (b *ErrorBuilder) Build() *AppError {
	// Set default severity if not specified
	if b.error.Severity == "" {
		switch b.error.Type {
		case ErrorTypeValidation, ErrorTypeConfiguration:
			b.error.Severity = SeverityMedium
		case ErrorTypeNetwork, ErrorTypeTimeout:
			b.error.Severity = SeverityHigh
		case ErrorTypeInternal, ErrorTypeResource:
			b.error.Severity = SeverityCritical
		default:
			b.error.Severity = SeverityMedium
		}
	}

	return b.error
}

// Predefined error constructors for common scenarios

// ValidationError creates a validation error
func ValidationError(component, field, message string) *AppError {
	return NewError(ErrorTypeValidation, component, "VALIDATION_FAILED", message).
		WithDetails(fmt.Sprintf("Field: %s", field)).
		WithSeverity(SeverityMedium).
		WithRecoverable(true).
		Build()
}

// NetworkError creates a network-related error
func NetworkError(component, operation string, cause error) *AppError {
	return NewError(ErrorTypeNetwork, component, "NETWORK_ERROR", "Network operation failed").
		WithOperation(operation).
		WithCause(cause).
		WithSeverity(SeverityHigh).
		WithRecoverable(true).
		Build()
}

// TimeoutError creates a timeout error
func TimeoutError(component, operation string, timeout time.Duration) *AppError {
	return NewError(ErrorTypeTimeout, component, "TIMEOUT", "Operation timed out").
		WithOperation(operation).
		WithDetails(fmt.Sprintf("Timeout: %v", timeout)).
		WithSeverity(SeverityHigh).
		WithRecoverable(true).
		Build()
}

// CompilationError creates a function compilation error
func CompilationError(component, details string, cause error) *AppError {
	return NewError(ErrorTypeCompilation, component, "COMPILATION_FAILED", "Function compilation failed").
		WithDetails(details).
		WithCause(cause).
		WithSeverity(SeverityMedium).
		WithRecoverable(true).
		Build()
}

// TestRunningError creates an error for when a test is already running
func TestRunningError(component string) *AppError {
	return NewError(ErrorTypeTestRunning, component, "TEST_ALREADY_RUNNING", "A test is already running").
		WithSeverity(SeverityMedium).
		WithRecoverable(true).
		WithHTTPStatus(http.StatusConflict).
		Build()
}

// TestStoppedError creates an error for when no test is running
func TestStoppedError(component string) *AppError {
	return NewError(ErrorTypeTestStopped, component, "NO_TEST_RUNNING", "No test is currently running").
		WithSeverity(SeverityMedium).
		WithRecoverable(true).
		WithHTTPStatus(http.StatusConflict).
		Build()
}

// InternalError creates an internal system error
func InternalError(component, operation string, cause error) *AppError {
	return NewError(ErrorTypeInternal, component, "INTERNAL_ERROR", "Internal system error").
		WithOperation(operation).
		WithCause(cause).
		WithSeverity(SeverityCritical).
		WithRecoverable(false).
		Build()
}

// ResourceError creates a resource-related error
func ResourceError(component, resource, message string) *AppError {
	return NewError(ErrorTypeResource, component, "RESOURCE_ERROR", message).
		WithDetails(fmt.Sprintf("Resource: %s", resource)).
		WithSeverity(SeverityHigh).
		WithRecoverable(false).
		Build()
}
