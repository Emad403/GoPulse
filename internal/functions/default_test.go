package functions

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestNewDefaultHTTPFunction(t *testing.T) {
	tests := []struct {
		name        string
		targetURL   string
		method      string
		wantMethod  string
		wantContent string
	}{
		{
			name:        "GET function",
			targetURL:   "http://example.com",
			method:      "GET",
			wantMethod:  "GET",
			wantContent: "",
		},
		{
			name:        "POST function",
			targetURL:   "http://example.com/api",
			method:      "POST",
			wantMethod:  "POST",
			wantContent: "application/json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn := NewDefaultHTTPFunction(tt.targetURL, tt.method)

			if fn.targetURL != tt.targetURL {
				t.Errorf("NewDefaultHTTPFunction() targetURL = %v, want %v", fn.targetURL, tt.targetURL)
			}

			if fn.method != tt.wantMethod {
				t.Errorf("NewDefaultHTTPFunction() method = %v, want %v", fn.method, tt.wantMethod)
			}

			if fn.contentType != tt.wantContent {
				t.Errorf("NewDefaultHTTPFunction() contentType = %v, want %v", fn.contentType, tt.wantContent)
			}
		})
	}
}

func TestDefaultHTTPFunction_GenerateRequest_GET(t *testing.T) {
	fn := NewDefaultHTTPFunction("http://example.com/test", "GET")

	req, err := fn.GenerateRequest()
	if err != nil {
		t.Fatalf("GenerateRequest() error = %v", err)
	}

	if req.Method != "GET" {
		t.Errorf("GenerateRequest() method = %v, want GET", req.Method)
	}

	if req.URL.String() != "http://example.com/test" {
		t.Errorf("GenerateRequest() URL = %v, want http://example.com/test", req.URL.String())
	}

	if req.Body != nil {
		t.Error("GenerateRequest() GET request should not have body")
	}

	// Check headers
	if req.Header.Get("User-Agent") != "Go-Load-Tester/1.0" {
		t.Errorf("GenerateRequest() User-Agent = %v, want Go-Load-Tester/1.0", req.Header.Get("User-Agent"))
	}

	if req.Header.Get("Accept") != "application/json" {
		t.Errorf("GenerateRequest() Accept = %v, want application/json", req.Header.Get("Accept"))
	}
}

func TestDefaultHTTPFunction_GenerateRequest_POST(t *testing.T) {
	fn := NewDefaultHTTPFunction("http://example.com/api", "POST")

	req, err := fn.GenerateRequest()
	if err != nil {
		t.Fatalf("GenerateRequest() error = %v", err)
	}

	if req.Method != "POST" {
		t.Errorf("GenerateRequest() method = %v, want POST", req.Method)
	}

	if req.URL.String() != "http://example.com/api" {
		t.Errorf("GenerateRequest() URL = %v, want http://example.com/api", req.URL.String())
	}

	if req.Body == nil {
		t.Fatal("GenerateRequest() POST request should have body")
	}

	// Check Content-Type header
	if req.Header.Get("Content-Type") != "application/json" {
		t.Errorf("GenerateRequest() Content-Type = %v, want application/json", req.Header.Get("Content-Type"))
	}

	// Read and validate JSON body
	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("Failed to read request body: %v", err)
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		t.Fatalf("Failed to unmarshal JSON payload: %v", err)
	}

	// Validate payload structure
	requiredFields := []string{"id", "timestamp", "message", "data"}
	for _, field := range requiredFields {
		if _, exists := payload[field]; !exists {
			t.Errorf("GenerateRequest() payload missing field: %s", field)
		}
	}

	// Validate data sub-object
	data, ok := payload["data"].(map[string]interface{})
	if !ok {
		t.Fatal("GenerateRequest() payload 'data' field should be an object")
	}

	dataFields := []string{"value", "active", "tags"}
	for _, field := range dataFields {
		if _, exists := data[field]; !exists {
			t.Errorf("GenerateRequest() payload data missing field: %s", field)
		}
	}
}

func TestDefaultHTTPFunction_GenerateRequest_UnsupportedMethod(t *testing.T) {
	fn := NewDefaultHTTPFunction("http://example.com", "PATCH")

	_, err := fn.GenerateRequest()
	if err == nil {
		t.Error("GenerateRequest() should return error for unsupported method")
	}

	if !strings.Contains(err.Error(), "unsupported HTTP method") {
		t.Errorf("GenerateRequest() error = %v, want error containing 'unsupported HTTP method'", err)
	}
}

func TestDefaultHTTPFunction_GetMetadata(t *testing.T) {
	tests := []struct {
		name            string
		method          string
		wantName        string
		wantHTTPMethod  string
		wantContentType string
	}{
		{
			name:            "GET metadata",
			method:          "GET",
			wantName:        "DefaultGETFunction",
			wantHTTPMethod:  "GET",
			wantContentType: "",
		},
		{
			name:            "POST metadata",
			method:          "POST",
			wantName:        "DefaultPOSTFunction",
			wantHTTPMethod:  "POST",
			wantContentType: "application/json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn := NewDefaultHTTPFunction("http://example.com", tt.method)
			metadata := fn.GetMetadata()

			if metadata.Name != tt.wantName {
				t.Errorf("GetMetadata() Name = %v, want %v", metadata.Name, tt.wantName)
			}

			if metadata.HTTPMethod != tt.wantHTTPMethod {
				t.Errorf("GetMetadata() HTTPMethod = %v, want %v", metadata.HTTPMethod, tt.wantHTTPMethod)
			}

			if metadata.ContentType != tt.wantContentType {
				t.Errorf("GetMetadata() ContentType = %v, want %v", metadata.ContentType, tt.wantContentType)
			}

			if metadata.Description == "" {
				t.Error("GetMetadata() Description should not be empty")
			}
		})
	}
}

func TestDefaultHTTPFunction_GenerateRequest_Randomization(t *testing.T) {
	fn := NewDefaultHTTPFunction("http://example.com/api", "POST")

	// Generate multiple requests to test randomization
	requests := make([]*http.Request, 5)
	payloads := make([]map[string]interface{}, 5)

	for i := 0; i < 5; i++ {
		req, err := fn.GenerateRequest()
		if err != nil {
			t.Fatalf("GenerateRequest() error = %v", err)
		}

		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatalf("Failed to read request body: %v", err)
		}

		var payload map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &payload); err != nil {
			t.Fatalf("Failed to unmarshal JSON payload: %v", err)
		}

		requests[i] = req
		payloads[i] = payload
	}

	// Check that at least some values are different (randomization working)
	allIDsSame := true
	allMessagesSame := true

	firstID := payloads[0]["id"]
	firstMessage := payloads[0]["message"]

	for i := 1; i < 5; i++ {
		if payloads[i]["id"] != firstID {
			allIDsSame = false
		}
		if payloads[i]["message"] != firstMessage {
			allMessagesSame = false
		}
	}

	if allIDsSame && allMessagesSame {
		t.Error("GenerateRequest() should generate randomized data, but all values are identical")
	}
}
