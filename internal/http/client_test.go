package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang-load-tester/internal/errors"
)

func TestLoadTestClient_Do_Success(t *testing.T) {
	// Create a test server that responds successfully
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))
	defer server.Close()

	client := NewLoadTestClient(DefaultClientConfig())
	req, _ := http.NewRequest("GET", server.URL, nil)

	resp, appErr := client.Do(req)

	if appErr != nil {
		t.Fatalf("Expected no error, got: %v", appErr)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got: %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestLoadTestClient_Do_Timeout(t *testing.T) {
	// Create a test server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second) // Delay longer than client timeout
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Configure client with short timeout
	config := DefaultClientConfig()
	config.Timeout = 100 * time.Millisecond
	config.RetryAttempts = 0 // No retries for this test

	client := NewLoadTestClient(config)
	req, _ := http.NewRequest("GET", server.URL, nil)

	resp, appErr := client.Do(req)

	if appErr == nil {
		t.Fatal("Expected timeout error, got nil")
	}
	if appErr.Type != errors.ErrorTypeTimeout {
		t.Fatalf("Expected timeout error, got: %s", appErr.Type)
	}
	if resp != nil {
		t.Fatal("Expected nil response on timeout")
	}
}

func TestLoadTestClient_Do_RetryOnServerError(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
		} else {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("success"))
		}
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.RetryAttempts = 3
	config.RetryDelay = 10 * time.Millisecond

	client := NewLoadTestClient(config)
	req, _ := http.NewRequest("GET", server.URL, nil)

	resp, appErr := client.Do(req)

	if appErr != nil {
		t.Fatalf("Expected success after retries, got: %v", appErr)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got: %d", resp.StatusCode)
	}
	if attempts != 3 {
		t.Fatalf("Expected 3 attempts, got: %d", attempts)
	}
	resp.Body.Close()
}

func TestLoadTestClient_Do_ExhaustRetries(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.RetryAttempts = 2
	config.RetryDelay = 10 * time.Millisecond

	client := NewLoadTestClient(config)
	req, _ := http.NewRequest("GET", server.URL, nil)

	resp, appErr := client.Do(req)

	// After exhausting retries, we should get the response with the error status code
	// but no AppError since it's a valid HTTP response
	if appErr != nil {
		t.Fatalf("Expected no AppError after exhausting retries, got: %v", appErr)
	}
	if resp == nil || resp.StatusCode != http.StatusInternalServerError {
		t.Fatal("Expected response with 500 status code")
	}
	resp.Body.Close()
}

func TestLoadTestClient_Do_NonRetryableError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest) // 400 is not retryable
	}))
	defer server.Close()

	config := DefaultClientConfig()
	config.RetryAttempts = 3

	client := NewLoadTestClient(config)
	req, _ := http.NewRequest("GET", server.URL, nil)

	resp, appErr := client.Do(req)

	if appErr != nil {
		t.Fatalf("Expected no error for non-retryable status, got: %v", appErr)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got: %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestLoadTestClient_DoWithContext_Cancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewLoadTestClient(DefaultClientConfig())
	req, _ := http.NewRequest("GET", server.URL, nil)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	resp, appErr := client.DoWithContext(ctx, req)

	if appErr == nil {
		t.Fatal("Expected context cancellation error, got nil")
	}
	if appErr.Type != errors.ErrorTypeTimeout {
		t.Fatalf("Expected timeout error type, got: %s", appErr.Type)
	}
	if resp != nil {
		t.Fatal("Expected nil response on context cancellation")
	}
}

func TestErrorClassification(t *testing.T) {
	client := NewLoadTestClient(DefaultClientConfig())
	req, _ := http.NewRequest("GET", "http://example.com", nil)

	tests := []struct {
		name         string
		err          error
		expectedType errors.ErrorType
	}{
		{
			name:         "timeout error",
			err:          context.DeadlineExceeded,
			expectedType: errors.ErrorTypeTimeout,
		},
		{
			name:         "context cancelled",
			err:          context.Canceled,
			expectedType: errors.ErrorTypeExecution,
		},
		{
			name:         "connection refused",
			err:          fmt.Errorf("connection refused"),
			expectedType: errors.ErrorTypeNetwork,
		},
		{
			name:         "dns error",
			err:          fmt.Errorf("no such host"),
			expectedType: errors.ErrorTypeNetwork,
		},
		{
			name:         "tls error",
			err:          fmt.Errorf("tls handshake failed"),
			expectedType: errors.ErrorTypeNetwork,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appErr := client.categorizeError(tt.err, req, time.Second)
			if appErr.Type != tt.expectedType {
				t.Errorf("Expected error type %s, got %s", tt.expectedType, appErr.Type)
			}
		})
	}
}

func TestRetryableStatusCodes(t *testing.T) {
	client := NewLoadTestClient(DefaultClientConfig())

	retryableCodes := []int{
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout,
	}

	nonRetryableCodes := []int{
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusForbidden,
		http.StatusNotFound,
	}

	for _, code := range retryableCodes {
		if !client.isRetryableStatusCode(code) {
			t.Errorf("Expected status code %d to be retryable", code)
		}
	}

	for _, code := range nonRetryableCodes {
		if client.isRetryableStatusCode(code) {
			t.Errorf("Expected status code %d to be non-retryable", code)
		}
	}
}

func TestClientConfiguration(t *testing.T) {
	config := &ClientConfig{
		Timeout:         5 * time.Second,
		ConnectTimeout:  2 * time.Second,
		RetryAttempts:   5,
		RetryDelay:      500 * time.Millisecond,
		MaxIdleConns:    50,
		MaxConnsPerHost: 5,
		InsecureSkipTLS: true,
	}

	client := NewLoadTestClient(config)
	stats := client.GetStats()

	if stats["timeout"] != config.Timeout {
		t.Errorf("Expected timeout %v, got %v", config.Timeout, stats["timeout"])
	}
	if stats["retryAttempts"] != config.RetryAttempts {
		t.Errorf("Expected retry attempts %d, got %v", config.RetryAttempts, stats["retryAttempts"])
	}
}

func BenchmarkLoadTestClient_Do(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer server.Close()

	client := NewLoadTestClient(DefaultClientConfig())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", server.URL, nil)
		resp, appErr := client.Do(req)
		if appErr != nil {
			b.Fatalf("Unexpected error: %v", appErr)
		}
		resp.Body.Close()
	}
}
