package errors

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestAppError_Error(t *testing.T) {
	appErr := &AppError{
		Type:      ErrorTypeValidation,
		Code:      "INVALID_INPUT",
		Message:   "Invalid input provided",
		Details:   "Field 'name' is required",
		Component: "validator",
		Timestamp: time.Now(),
	}

	expected := "[validator:INVALID_INPUT] Invalid input provided: Field 'name' is required"
	if appErr.Error() != expected {
		t.Errorf("Expected error string %q, got %q", expected, appErr.Error())
	}
}

func TestAppError_ErrorWithoutDetails(t *testing.T) {
	appErr := &AppError{
		Type:      ErrorTypeNetwork,
		Code:      "CONNECTION_FAILED",
		Message:   "Connection failed",
		Component: "http_client",
		Timestamp: time.Now(),
	}

	expected := "[http_client:CONNECTION_FAILED] Connection failed"
	if appErr.Error() != expected {
		t.Errorf("Expected error string %q, got %q", expected, appErr.Error())
	}
}

func TestAppError_GetHTTPStatus(t *testing.T) {
	tests := []struct {
		errorType      ErrorType
		expectedStatus int
	}{
		{ErrorTypeValidation, http.StatusBadRequest},
		{ErrorTypeConfiguration, http.StatusBadRequest},
		{ErrorTypeAuth, http.StatusUnauthorized},
		{ErrorTypeResource, http.StatusConflict},
		{ErrorTypeNetwork, http.StatusServiceUnavailable},
		{ErrorTypeTimeout, http.StatusServiceUnavailable},
		{ErrorTypeTestRunning, http.StatusConflict},
		{ErrorTypeInternal, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(string(tt.errorType), func(t *testing.T) {
			appErr := &AppError{Type: tt.errorType}
			if status := appErr.GetHTTPStatus(); status != tt.expectedStatus {
				t.Errorf("Expected HTTP status %d for error type %s, got %d",
					tt.expectedStatus, tt.errorType, status)
			}
		})
	}
}

func TestAppError_GetHTTPStatusCustom(t *testing.T) {
	appErr := &AppError{
		Type:       ErrorTypeValidation,
		HTTPStatus: http.StatusTeapot,
	}

	if status := appErr.GetHTTPStatus(); status != http.StatusTeapot {
		t.Errorf("Expected custom HTTP status %d, got %d", http.StatusTeapot, status)
	}
}

func TestErrorBuilder(t *testing.T) {
	cause := fmt.Errorf("underlying error")

	appErr := NewError(ErrorTypeNetwork, "test_component", "TEST_CODE", "Test message").
		WithSeverity(SeverityHigh).
		WithDetails("Additional details").
		WithCause(cause).
		WithOperation("test_operation").
		WithRecoverable(true).
		WithHTTPStatus(http.StatusServiceUnavailable).
		Build()

	if appErr.Type != ErrorTypeNetwork {
		t.Errorf("Expected error type %s, got %s", ErrorTypeNetwork, appErr.Type)
	}
	if appErr.Severity != SeverityHigh {
		t.Errorf("Expected severity %s, got %s", SeverityHigh, appErr.Severity)
	}
	if appErr.Code != "TEST_CODE" {
		t.Errorf("Expected code TEST_CODE, got %s", appErr.Code)
	}
	if appErr.Message != "Test message" {
		t.Errorf("Expected message 'Test message', got %s", appErr.Message)
	}
	if appErr.Details != "Additional details" {
		t.Errorf("Expected details 'Additional details', got %s", appErr.Details)
	}
	if appErr.Cause != cause {
		t.Errorf("Expected cause to be set")
	}
	if appErr.Operation != "test_operation" {
		t.Errorf("Expected operation 'test_operation', got %s", appErr.Operation)
	}
	if !appErr.Recoverable {
		t.Error("Expected error to be recoverable")
	}
	if appErr.HTTPStatus != http.StatusServiceUnavailable {
		t.Errorf("Expected HTTP status %d, got %d", http.StatusServiceUnavailable, appErr.HTTPStatus)
	}
	if appErr.Component != "test_component" {
		t.Errorf("Expected component 'test_component', got %s", appErr.Component)
	}
}

func TestErrorBuilder_DefaultSeverity(t *testing.T) {
	tests := []struct {
		errorType        ErrorType
		expectedSeverity ErrorSeverity
	}{
		{ErrorTypeValidation, SeverityMedium},
		{ErrorTypeConfiguration, SeverityMedium},
		{ErrorTypeNetwork, SeverityHigh},
		{ErrorTypeTimeout, SeverityHigh},
		{ErrorTypeInternal, SeverityCritical},
		{ErrorTypeResource, SeverityCritical},
		{ErrorTypeExecution, SeverityMedium},
	}

	for _, tt := range tests {
		t.Run(string(tt.errorType), func(t *testing.T) {
			appErr := NewError(tt.errorType, "component", "CODE", "message").Build()
			if appErr.Severity != tt.expectedSeverity {
				t.Errorf("Expected default severity %s for error type %s, got %s",
					tt.expectedSeverity, tt.errorType, appErr.Severity)
			}
		})
	}
}

func TestPredefinedErrorConstructors(t *testing.T) {
	t.Run("ValidationError", func(t *testing.T) {
		err := ValidationError("component", "field", "message")
		if err.Type != ErrorTypeValidation {
			t.Errorf("Expected validation error type, got %s", err.Type)
		}
		if err.Code != "VALIDATION_FAILED" {
			t.Errorf("Expected code VALIDATION_FAILED, got %s", err.Code)
		}
		if !err.Recoverable {
			t.Error("Expected validation error to be recoverable")
		}
	})

	t.Run("NetworkError", func(t *testing.T) {
		cause := fmt.Errorf("network issue")
		err := NetworkError("component", "operation", cause)
		if err.Type != ErrorTypeNetwork {
			t.Errorf("Expected network error type, got %s", err.Type)
		}
		if err.Cause != cause {
			t.Error("Expected cause to be set")
		}
		if !err.Recoverable {
			t.Error("Expected network error to be recoverable")
		}
	})

	t.Run("TimeoutError", func(t *testing.T) {
		timeout := 30 * time.Second
		err := TimeoutError("component", "operation", timeout)
		if err.Type != ErrorTypeTimeout {
			t.Errorf("Expected timeout error type, got %s", err.Type)
		}
		if !err.Recoverable {
			t.Error("Expected timeout error to be recoverable")
		}
	})

	t.Run("CompilationError", func(t *testing.T) {
		cause := fmt.Errorf("syntax error")
		err := CompilationError("component", "details", cause)
		if err.Type != ErrorTypeCompilation {
			t.Errorf("Expected compilation error type, got %s", err.Type)
		}
		if err.Cause != cause {
			t.Error("Expected cause to be set")
		}
	})

	t.Run("TestRunningError", func(t *testing.T) {
		err := TestRunningError("component")
		if err.Type != ErrorTypeTestRunning {
			t.Errorf("Expected test running error type, got %s", err.Type)
		}
		if err.GetHTTPStatus() != http.StatusConflict {
			t.Errorf("Expected HTTP status %d, got %d", http.StatusConflict, err.GetHTTPStatus())
		}
	})

	t.Run("TestStoppedError", func(t *testing.T) {
		err := TestStoppedError("component")
		if err.Type != ErrorTypeTestStopped {
			t.Errorf("Expected test stopped error type, got %s", err.Type)
		}
		if err.GetHTTPStatus() != http.StatusConflict {
			t.Errorf("Expected HTTP status %d, got %d", http.StatusConflict, err.GetHTTPStatus())
		}
	})

	t.Run("InternalError", func(t *testing.T) {
		cause := fmt.Errorf("internal issue")
		err := InternalError("component", "operation", cause)
		if err.Type != ErrorTypeInternal {
			t.Errorf("Expected internal error type, got %s", err.Type)
		}
		if err.Recoverable {
			t.Error("Expected internal error to be non-recoverable")
		}
	})

	t.Run("ResourceError", func(t *testing.T) {
		err := ResourceError("component", "resource", "message")
		if err.Type != ErrorTypeResource {
			t.Errorf("Expected resource error type, got %s", err.Type)
		}
		if err.Recoverable {
			t.Error("Expected resource error to be non-recoverable")
		}
	})
}

func TestAppError_Unwrap(t *testing.T) {
	cause := fmt.Errorf("underlying error")
	appErr := &AppError{Cause: cause}

	if unwrapped := appErr.Unwrap(); unwrapped != cause {
		t.Errorf("Expected unwrapped error to be %v, got %v", cause, unwrapped)
	}
}

func TestAppError_IsRecoverable(t *testing.T) {
	recoverableErr := &AppError{Recoverable: true}
	nonRecoverableErr := &AppError{Recoverable: false}

	if !recoverableErr.IsRecoverable() {
		t.Error("Expected recoverable error to return true")
	}
	if nonRecoverableErr.IsRecoverable() {
		t.Error("Expected non-recoverable error to return false")
	}
}
