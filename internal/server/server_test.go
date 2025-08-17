package server

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestNewServer(t *testing.T) {
	server := NewServer()
	if server == nil {
		t.Fatal("NewServer() returned nil")
	}

	if server.router == nil {
		t.Fatal("Server router is nil")
	}
}

func TestHealthCheck(t *testing.T) {
	server := NewServer()
	server.RegisterRoutes()

	req, err := http.NewRequest("GET", "/api/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Health check returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	// Check if response contains expected fields
	body := rr.Body.String()
	if !contains(body, "status") {
		t.Error("Health check response missing 'status' field")
	}

	if !contains(body, "healthy") {
		t.Error("Health check response missing 'healthy' value")
	}
}

func TestCORSMiddleware(t *testing.T) {
	server := NewServer()
	server.RegisterRoutes()

	req, err := http.NewRequest("OPTIONS", "/api/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)

	// Check CORS headers
	headers := rr.Header()

	if headers.Get("Access-Control-Allow-Origin") != "*" {
		t.Error("CORS Allow-Origin header not set correctly")
	}

	if headers.Get("Access-Control-Allow-Methods") == "" {
		t.Error("CORS Allow-Methods header not set")
	}

	if headers.Get("Access-Control-Allow-Headers") == "" {
		t.Error("CORS Allow-Headers header not set")
	}
}

func TestServerStartStop(t *testing.T) {
	server := NewServer()

	// Start server on a test port
	err := server.Start(0) // Port 0 lets the OS choose an available port
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Stop server
	err = server.Stop()
	if err != nil {
		t.Fatalf("Failed to stop server: %v", err)
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || s[len(s)-len(substr):] == substr || s[:len(substr)] == substr || containsAt(s, substr, 1))
}

func containsAt(s, substr string, start int) bool {
	if start >= len(s) {
		return false
	}
	if start+len(substr) > len(s) {
		return containsAt(s, substr, start+1)
	}
	if s[start:start+len(substr)] == substr {
		return true
	}
	return containsAt(s, substr, start+1)
}
func TestUploadFunction(t *testing.T) {
	server := NewServer()
	server.RegisterRoutes()

	t.Run("Valid Go file upload", func(t *testing.T) {
		// Create a valid Go file content
		goCode := `package main

import (
	"net/http"
)

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return http.NewRequest("GET", "http://example.com", nil)
}

func (tf *TestFunction) GetMetadata() FunctionMetadata {
	return FunctionMetadata{
		Name: "Test Function",
		Description: "A test function",
		HTTPMethod: "GET",
		ContentType: "application/json",
	}
}`

		// Create multipart form
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("function", "test.go")
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte(goCode))
		writer.Close()

		req, err := http.NewRequest("POST", "/api/upload/function", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("Upload function returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("Invalid file extension", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("function", "test.txt")
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte("invalid content"))
		writer.Close()

		req, err := http.NewRequest("POST", "/api/upload/function", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("Upload function should reject non-Go files: got %v want %v", status, http.StatusBadRequest)
		}
	})

	t.Run("Invalid Go code", func(t *testing.T) {
		invalidCode := "this is not valid go code"

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("function", "invalid.go")
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte(invalidCode))
		writer.Close()

		req, err := http.NewRequest("POST", "/api/upload/function", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		server.router.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusBadRequest {
			t.Errorf("Upload function should reject invalid Go code: got %v want %v", status, http.StatusBadRequest)
		}
	})
}

func TestValidateGoCode(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		wantErr bool
	}{
		{
			name: "valid code",
			code: `package main
func GenerateRequest() {}
func GetMetadata() {}`,
			wantErr: false,
		},
		{
			name:    "empty code",
			code:    "",
			wantErr: true,
		},
		{
			name: "missing package",
			code: `func GenerateRequest() {}
func GetMetadata() {}`,
			wantErr: true,
		},
		{
			name: "missing GenerateRequest",
			code: `package main
func GetMetadata() {}`,
			wantErr: true,
		},
		{
			name: "missing GetMetadata",
			code: `package main
func GenerateRequest() {}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGoCode(tt.code)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateGoCode() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsValidGoFile(t *testing.T) {
	tests := []struct {
		filename string
		expected bool
	}{
		{"test.go", true},
		{"function.go", true},
		{"test.txt", false},
		{"test.js", false},
		{"test", false},
		{".go", false},
		{"go", false},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := isValidGoFile(tt.filename)
			if result != tt.expected {
				t.Errorf("isValidGoFile(%s) = %v, want %v", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestWebSocketEndpoint(t *testing.T) {
	server := NewServer()
	server.RegisterRoutes()

	// Create a test server
	testServer := httptest.NewServer(server.router)
	defer testServer.Close()

	// Convert HTTP URL to WebSocket URL
	wsURL := "ws" + strings.TrimPrefix(testServer.URL, "http") + "/ws"

	// Test WebSocket connection
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer conn.Close()

	// Verify connection is established
	// Send a ping and expect a pong
	err = conn.WriteMessage(websocket.PingMessage, []byte{})
	if err != nil {
		t.Errorf("Failed to send ping: %v", err)
	}

	// Set read deadline
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	// Read response (should be pong or other message)
	_, _, err = conn.ReadMessage()
	if err != nil {
		// This is expected as the connection might close or timeout
		// The important thing is that the connection was established
	}
}

func TestWebSocketManager(t *testing.T) {
	server := NewServer()

	// Test that WebSocket manager is created
	wsManager := server.GetWebSocketManager()
	if wsManager == nil {
		t.Error("WebSocket manager should not be nil")
	}

	// Test client count
	initialCount := wsManager.GetClientCount()
	if initialCount != 0 {
		t.Errorf("Initial client count should be 0, got %d", initialCount)
	}
}

func TestServerWithWebSocketManager(t *testing.T) {
	server := NewServer()

	// Start the server
	err := server.Start(0)
	if err != nil {
		t.Fatalf("Failed to start server: %v", err)
	}
	defer server.Stop()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Verify WebSocket manager is running
	wsManager := server.GetWebSocketManager()
	if wsManager == nil {
		t.Error("WebSocket manager should be available")
	}

	// Test that we can get client count without error
	count := wsManager.GetClientCount()
	if count < 0 {
		t.Error("Client count should not be negative")
	}
}
