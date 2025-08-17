package functions

import (
	"strings"
	"testing"
)

func TestGetAvailableFunctions(t *testing.T) {
	functions := GetAvailableFunctions()

	expectedFunctions := []string{"default_get", "default_post", "protobuf_example"}

	if len(functions) != len(expectedFunctions) {
		t.Errorf("GetAvailableFunctions() returned %d functions, want %d", len(functions), len(expectedFunctions))
	}

	for _, expected := range expectedFunctions {
		if _, exists := functions[expected]; !exists {
			t.Errorf("GetAvailableFunctions() missing function: %s", expected)
		}
	}
}

func TestCreateRequestFunction(t *testing.T) {
	testURL := "http://example.com/test"

	tests := []struct {
		name         string
		functionName string
		wantError    bool
		wantType     string
	}{
		{
			name:         "default_get function",
			functionName: "default_get",
			wantError:    false,
			wantType:     "*functions.DefaultHTTPFunction",
		},
		{
			name:         "default_post function",
			functionName: "default_post",
			wantError:    false,
			wantType:     "*functions.DefaultHTTPFunction",
		},
		{
			name:         "protobuf_example function",
			functionName: "protobuf_example",
			wantError:    false,
			wantType:     "*functions.ProtobufExampleFunction",
		},
		{
			name:         "unknown function",
			functionName: "unknown_function",
			wantError:    true,
			wantType:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fn, err := CreateRequestFunction(tt.functionName, testURL)

			if tt.wantError {
				if err == nil {
					t.Errorf("CreateRequestFunction() should return error for %s", tt.functionName)
				}
				if !strings.Contains(err.Error(), "unknown function type") {
					t.Errorf("CreateRequestFunction() error should mention 'unknown function type', got: %v", err)
				}
				return
			}

			if err != nil {
				t.Errorf("CreateRequestFunction() unexpected error: %v", err)
				return
			}

			if fn == nil {
				t.Error("CreateRequestFunction() should return non-nil function")
				return
			}

			// Test that the function works
			req, err := fn.GenerateRequest()
			if err != nil {
				t.Errorf("Generated function GenerateRequest() error: %v", err)
				return
			}

			if req.URL.String() != testURL {
				t.Errorf("Generated function URL = %v, want %v", req.URL.String(), testURL)
			}

			// Test metadata
			metadata := fn.GetMetadata()
			if metadata.Name == "" {
				t.Error("Generated function should have non-empty metadata name")
			}
		})
	}
}

func TestCreateRequestFunction_FunctionBehavior(t *testing.T) {
	testURL := "http://example.com/api"

	// Test default_get
	getFn, err := CreateRequestFunction("default_get", testURL)
	if err != nil {
		t.Fatalf("CreateRequestFunction(default_get) error: %v", err)
	}

	getReq, err := getFn.GenerateRequest()
	if err != nil {
		t.Fatalf("default_get GenerateRequest() error: %v", err)
	}

	if getReq.Method != "GET" {
		t.Errorf("default_get method = %v, want GET", getReq.Method)
	}

	if getReq.Body != nil {
		t.Error("default_get should not have body")
	}

	// Test default_post
	postFn, err := CreateRequestFunction("default_post", testURL)
	if err != nil {
		t.Fatalf("CreateRequestFunction(default_post) error: %v", err)
	}

	postReq, err := postFn.GenerateRequest()
	if err != nil {
		t.Fatalf("default_post GenerateRequest() error: %v", err)
	}

	if postReq.Method != "POST" {
		t.Errorf("default_post method = %v, want POST", postReq.Method)
	}

	if postReq.Body == nil {
		t.Error("default_post should have body")
	}

	// Test protobuf_example
	protobufFn, err := CreateRequestFunction("protobuf_example", testURL)
	if err != nil {
		t.Fatalf("CreateRequestFunction(protobuf_example) error: %v", err)
	}

	protobufReq, err := protobufFn.GenerateRequest()
	if err != nil {
		t.Fatalf("protobuf_example GenerateRequest() error: %v", err)
	}

	if protobufReq.Method != "POST" {
		t.Errorf("protobuf_example method = %v, want POST", protobufReq.Method)
	}

	if protobufReq.Body == nil {
		t.Error("protobuf_example should have body")
	}

	if protobufReq.Header.Get("X-Protobuf-Example") != "true" {
		t.Error("protobuf_example should have X-Protobuf-Example header")
	}
}

func TestExampleIntegration(t *testing.T) {
	// This test just ensures ExampleIntegration doesn't panic
	// In a real scenario, you might capture output and validate it
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ExampleIntegration() panicked: %v", r)
		}
	}()

	ExampleIntegration()
}
