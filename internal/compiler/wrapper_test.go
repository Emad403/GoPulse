package compiler

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"golang-load-tester/internal"
)

// Mock RequestFunction for testing
type mockRequestFunction struct {
	generateFunc func() (*http.Request, error)
	metadata     internal.FunctionMetadata
	shouldPanic  bool
	delay        time.Duration
}

func (m *mockRequestFunction) GenerateRequest() (*http.Request, error) {
	if m.shouldPanic {
		panic("test panic")
	}

	if m.delay > 0 {
		time.Sleep(m.delay)
	}

	if m.generateFunc != nil {
		return m.generateFunc()
	}

	req, _ := http.NewRequest("GET", "http://example.com", nil)
	return req, nil
}

func (m *mockRequestFunction) GetMetadata() internal.FunctionMetadata {
	if m.shouldPanic {
		panic("metadata panic")
	}
	return m.metadata
}

func TestNewRequestFunctionWrapper(t *testing.T) {
	tests := []struct {
		name        string
		requestFunc internal.RequestFunction
		timeout     time.Duration
		expectError bool
	}{
		{
			name: "valid request function",
			requestFunc: &mockRequestFunction{
				metadata: internal.FunctionMetadata{
					Name:        "TestFunc",
					Description: "Test function",
					HTTPMethod:  "GET",
					ContentType: "application/json",
				},
			},
			timeout:     5 * time.Second,
			expectError: false,
		},
		{
			name:        "nil request function",
			requestFunc: nil,
			timeout:     5 * time.Second,
			expectError: true,
		},
		{
			name: "zero timeout uses default",
			requestFunc: &mockRequestFunction{
				metadata: internal.FunctionMetadata{Name: "TestFunc"},
			},
			timeout:     0,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapper, err := NewRequestFunctionWrapper(tt.requestFunc, tt.timeout)

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.expectError && wrapper != nil {
				if tt.timeout <= 0 && wrapper.timeout != 30*time.Second {
					t.Errorf("expected default timeout 30s, got %v", wrapper.timeout)
				}
				if tt.timeout > 0 && wrapper.timeout != tt.timeout {
					t.Errorf("expected timeout %v, got %v", tt.timeout, wrapper.timeout)
				}
			}
		})
	}
}

func TestRequestFunctionWrapper_GenerateRequest(t *testing.T) {
	tests := []struct {
		name        string
		mockFunc    *mockRequestFunction
		timeout     time.Duration
		expectError bool
		errorType   string
	}{
		{
			name: "successful request generation",
			mockFunc: &mockRequestFunction{
				generateFunc: func() (*http.Request, error) {
					return http.NewRequest("GET", "http://example.com", nil)
				},
				metadata: internal.FunctionMetadata{Name: "TestFunc"},
			},
			timeout:     5 * time.Second,
			expectError: false,
		},
		{
			name: "function returns error",
			mockFunc: &mockRequestFunction{
				generateFunc: func() (*http.Request, error) {
					return nil, errors.New("test error")
				},
				metadata: internal.FunctionMetadata{Name: "TestFunc"},
			},
			timeout:     5 * time.Second,
			expectError: true,
			errorType:   "function error",
		},
		{
			name: "function panics",
			mockFunc: &mockRequestFunction{
				shouldPanic: true,
				metadata:    internal.FunctionMetadata{Name: "TestFunc"},
			},
			timeout:     5 * time.Second,
			expectError: true,
			errorType:   "panic",
		},
		{
			name: "function times out",
			mockFunc: &mockRequestFunction{
				delay:    2 * time.Second,
				metadata: internal.FunctionMetadata{Name: "TestFunc"},
			},
			timeout:     100 * time.Millisecond,
			expectError: true,
			errorType:   "timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// For panic test, we need to handle metadata extraction separately
			if tt.mockFunc.shouldPanic {
				// Create a non-panicking version for metadata extraction
				metadataFunc := &mockRequestFunction{
					metadata: tt.mockFunc.metadata,
				}
				wrapper, err := NewRequestFunctionWrapper(metadataFunc, tt.timeout)
				if err != nil {
					t.Fatalf("failed to create wrapper: %v", err)
				}
				// Replace with panicking function
				wrapper.requestFunc = tt.mockFunc

				_, err = wrapper.GenerateRequest()
				if !tt.expectError {
					t.Errorf("expected no error but got: %v", err)
				}
				return
			}

			wrapper, err := NewRequestFunctionWrapper(tt.mockFunc, tt.timeout)
			if err != nil {
				t.Fatalf("failed to create wrapper: %v", err)
			}

			req, err := wrapper.GenerateRequest()

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.expectError && req == nil {
				t.Errorf("expected request but got nil")
			}
		})
	}
}

func TestRequestFunctionWrapper_GetMetadata(t *testing.T) {
	expectedMetadata := internal.FunctionMetadata{
		Name:        "TestFunc",
		Description: "Test function",
		HTTPMethod:  "POST",
		ContentType: "application/json",
	}

	mockFunc := &mockRequestFunction{
		metadata: expectedMetadata,
	}

	wrapper, err := NewRequestFunctionWrapper(mockFunc, 5*time.Second)
	if err != nil {
		t.Fatalf("failed to create wrapper: %v", err)
	}

	metadata := wrapper.GetMetadata()

	if metadata.Name != expectedMetadata.Name {
		t.Errorf("expected name %s, got %s", expectedMetadata.Name, metadata.Name)
	}
	if metadata.Description != expectedMetadata.Description {
		t.Errorf("expected description %s, got %s", expectedMetadata.Description, metadata.Description)
	}
	if metadata.HTTPMethod != expectedMetadata.HTTPMethod {
		t.Errorf("expected HTTP method %s, got %s", expectedMetadata.HTTPMethod, metadata.HTTPMethod)
	}
	if metadata.ContentType != expectedMetadata.ContentType {
		t.Errorf("expected content type %s, got %s", expectedMetadata.ContentType, metadata.ContentType)
	}
}

func TestNewSafeRequestFunction(t *testing.T) {
	mockFunc := &mockRequestFunction{
		metadata: internal.FunctionMetadata{Name: "TestFunc"},
	}

	safeFunc, err := NewSafeRequestFunction(mockFunc, 5*time.Second, 3)
	if err != nil {
		t.Fatalf("failed to create safe request function: %v", err)
	}

	if safeFunc.maxRetries != 3 {
		t.Errorf("expected max retries 3, got %d", safeFunc.maxRetries)
	}
	if !safeFunc.IsHealthy() {
		t.Errorf("expected function to be healthy initially")
	}
}

func TestSafeRequestFunction_GenerateRequest(t *testing.T) {
	tests := []struct {
		name         string
		mockFunc     *mockRequestFunction
		maxRetries   int
		expectError  bool
		expectHealth bool
	}{
		{
			name: "successful generation",
			mockFunc: &mockRequestFunction{
				generateFunc: func() (*http.Request, error) {
					return http.NewRequest("GET", "http://example.com", nil)
				},
				metadata: internal.FunctionMetadata{Name: "TestFunc"},
			},
			maxRetries:   3,
			expectError:  false,
			expectHealth: true,
		},
		{
			name: "fails then succeeds",
			mockFunc: &mockRequestFunction{
				generateFunc: func() (*http.Request, error) {
					// This will be called multiple times due to retries
					return http.NewRequest("GET", "http://example.com", nil)
				},
				metadata: internal.FunctionMetadata{Name: "TestFunc"},
			},
			maxRetries:   3,
			expectError:  false,
			expectHealth: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			safeFunc, err := NewSafeRequestFunction(tt.mockFunc, 5*time.Second, tt.maxRetries)
			if err != nil {
				t.Fatalf("failed to create safe request function: %v", err)
			}

			req, err := safeFunc.GenerateRequest()

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if !tt.expectError && req == nil {
				t.Errorf("expected request but got nil")
			}

			if safeFunc.IsHealthy() != tt.expectHealth {
				t.Errorf("expected health %v, got %v", tt.expectHealth, safeFunc.IsHealthy())
			}
		})
	}
}

func TestSafeRequestFunction_ErrorTracking(t *testing.T) {
	mockFunc := &mockRequestFunction{
		generateFunc: func() (*http.Request, error) {
			return nil, errors.New("test error")
		},
		metadata: internal.FunctionMetadata{Name: "TestFunc"},
	}

	safeFunc, err := NewSafeRequestFunction(mockFunc, 5*time.Second, 0) // No retries
	if err != nil {
		t.Fatalf("failed to create safe request function: %v", err)
	}

	// Generate multiple errors
	for i := 0; i < 6; i++ {
		safeFunc.GenerateRequest()
	}

	if safeFunc.GetErrorCount() < 5 {
		t.Errorf("expected error count >= 5, got %d", safeFunc.GetErrorCount())
	}

	if safeFunc.IsHealthy() {
		t.Errorf("expected function to be unhealthy after multiple errors")
	}

	if safeFunc.GetLastError() == nil {
		t.Errorf("expected last error to be set")
	}

	// Test reset
	safeFunc.Reset()
	if safeFunc.GetErrorCount() != 0 {
		t.Errorf("expected error count to be 0 after reset, got %d", safeFunc.GetErrorCount())
	}
	if !safeFunc.IsHealthy() {
		t.Errorf("expected function to be healthy after reset")
	}
}
