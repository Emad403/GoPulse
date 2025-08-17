package errors

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrorHandlingIntegration(t *testing.T) {
	// Test that we can create, handle, and respond with errors properly

	// Create a validation error
	validationErr := ValidationError("test_component", "test_field", "Test validation message")

	// Verify error properties
	if validationErr.Type != ErrorTypeValidation {
		t.Errorf("Expected validation error type, got %s", validationErr.Type)
	}

	if validationErr.GetHTTPStatus() != http.StatusBadRequest {
		t.Errorf("Expected HTTP 400, got %d", validationErr.GetHTTPStatus())
	}

	// Test error response writing
	recorder := httptest.NewRecorder()
	WriteErrorResponse(recorder, validationErr)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected HTTP 400 response, got %d", recorder.Code)
	}

	contentType := recorder.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected JSON content type, got %s", contentType)
	}

	// Test network error
	networkErr := NetworkError("http_client", "request", http.ErrServerClosed)
	if !networkErr.IsRecoverable() {
		t.Error("Expected network error to be recoverable")
	}

	// Test internal error
	internalErr := InternalError("engine", "process", http.ErrServerClosed)
	if internalErr.IsRecoverable() {
		t.Error("Expected internal error to be non-recoverable")
	}
}

func TestErrorChaining(t *testing.T) {
	// Test that error chaining works properly
	originalErr := http.ErrServerClosed

	networkErr := NetworkError("client", "request", originalErr)

	// Test unwrapping
	if networkErr.Unwrap() != originalErr {
		t.Error("Error unwrapping failed")
	}

	// Test error string contains information
	errorStr := networkErr.Error()
	if errorStr == "" {
		t.Error("Error string should not be empty")
	}
}
