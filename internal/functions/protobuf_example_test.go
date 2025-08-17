package functions

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

func TestNewProtobufExampleFunction(t *testing.T) {
	targetURL := "http://example.com/api/media"
	fn := NewProtobufExampleFunction(targetURL)

	if fn.targetURL != targetURL {
		t.Errorf("NewProtobufExampleFunction() targetURL = %v, want %v", fn.targetURL, targetURL)
	}
}

func TestProtobufExampleFunction_GenerateRequest(t *testing.T) {
	fn := NewProtobufExampleFunction("http://example.com/api/media")

	req, err := fn.GenerateRequest()
	if err != nil {
		t.Fatalf("GenerateRequest() error = %v", err)
	}

	// Verify HTTP method and URL
	if req.Method != "POST" {
		t.Errorf("GenerateRequest() method = %v, want POST", req.Method)
	}

	if req.URL.String() != "http://example.com/api/media" {
		t.Errorf("GenerateRequest() URL = %v, want http://example.com/api/media", req.URL.String())
	}

	// Verify headers
	if req.Header.Get("Content-Type") != "application/json" {
		t.Errorf("GenerateRequest() Content-Type = %v, want application/json", req.Header.Get("Content-Type"))
	}

	if req.Header.Get("User-Agent") != "Go-Load-Tester-Protobuf/1.0" {
		t.Errorf("GenerateRequest() User-Agent = %v, want Go-Load-Tester-Protobuf/1.0", req.Header.Get("User-Agent"))
	}

	if req.Header.Get("Accept") != "application/json" {
		t.Errorf("GenerateRequest() Accept = %v, want application/json", req.Header.Get("Accept"))
	}

	if req.Header.Get("X-Protobuf-Example") != "true" {
		t.Errorf("GenerateRequest() X-Protobuf-Example = %v, want true", req.Header.Get("X-Protobuf-Example"))
	}

	// Verify body exists and is valid JSON
	if req.Body == nil {
		t.Fatal("GenerateRequest() request should have body")
	}

	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("Failed to read request body: %v", err)
	}

	if len(bodyBytes) == 0 {
		t.Error("GenerateRequest() body should not be empty")
	}

	// Try to unmarshal the JSON data
	var mediaRequest MediaRequest
	if err := json.Unmarshal(bodyBytes, &mediaRequest); err != nil {
		t.Fatalf("Failed to unmarshal JSON data: %v", err)
	}

	// Verify required fields are populated
	if mediaRequest.MediaUuid == "" {
		t.Error("GenerateRequest() MediaUuid should not be empty")
	}

	if mediaRequest.UserId == "" {
		t.Error("GenerateRequest() UserId should not be empty")
	}

	if mediaRequest.Options == nil {
		t.Error("GenerateRequest() Options should not be nil")
	}

	if mediaRequest.Timestamp == 0 {
		t.Error("GenerateRequest() Timestamp should not be zero")
	}
}

func TestProtobufExampleFunction_GetMetadata(t *testing.T) {
	fn := NewProtobufExampleFunction("http://example.com/api/media")
	metadata := fn.GetMetadata()

	expectedName := "ProtobufExampleFunction"
	if metadata.Name != expectedName {
		t.Errorf("GetMetadata() Name = %v, want %v", metadata.Name, expectedName)
	}

	expectedHTTPMethod := "POST"
	if metadata.HTTPMethod != expectedHTTPMethod {
		t.Errorf("GetMetadata() HTTPMethod = %v, want %v", metadata.HTTPMethod, expectedHTTPMethod)
	}

	expectedContentType := "application/json"
	if metadata.ContentType != expectedContentType {
		t.Errorf("GetMetadata() ContentType = %v, want %v", metadata.ContentType, expectedContentType)
	}

	if metadata.Description == "" {
		t.Error("GetMetadata() Description should not be empty")
	}

	if !strings.Contains(metadata.Description, "protobuf") {
		t.Error("GetMetadata() Description should mention protobuf")
	}

	if !strings.Contains(metadata.Description, "MediaUuid") {
		t.Error("GetMetadata() Description should mention MediaUuid")
	}
}

func TestProtobufExampleFunction_Randomization(t *testing.T) {
	fn := NewProtobufExampleFunction("http://example.com/api/media")

	// Generate multiple requests to test randomization
	requests := make([]*MediaRequest, 5)

	for i := 0; i < 5; i++ {
		req, err := fn.GenerateRequest()
		if err != nil {
			t.Fatalf("GenerateRequest() error = %v", err)
		}

		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatalf("Failed to read request body: %v", err)
		}

		var mediaRequest MediaRequest
		if err := json.Unmarshal(bodyBytes, &mediaRequest); err != nil {
			t.Fatalf("Failed to unmarshal JSON data: %v", err)
		}

		requests[i] = &mediaRequest
	}

	// Check that MediaUuid values are different (randomization working)
	allUuidsSame := true
	allUserIdsSame := true

	firstUuid := requests[0].MediaUuid
	firstUserId := requests[0].UserId

	for i := 1; i < 5; i++ {
		if requests[i].MediaUuid != firstUuid {
			allUuidsSame = false
		}
		if requests[i].UserId != firstUserId {
			allUserIdsSame = false
		}
	}

	if allUuidsSame {
		t.Error("GenerateRequest() should generate different MediaUuid values, but all are identical")
	}

	if allUserIdsSame {
		t.Error("GenerateRequest() should generate different UserId values, but all are identical")
	}
}

func TestProtobufExampleFunction_MediaRequestValidation(t *testing.T) {
	fn := NewProtobufExampleFunction("http://example.com/api/media")

	req, err := fn.GenerateRequest()
	if err != nil {
		t.Fatalf("GenerateRequest() error = %v", err)
	}

	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("Failed to read request body: %v", err)
	}

	var mediaRequest MediaRequest
	if err := json.Unmarshal(bodyBytes, &mediaRequest); err != nil {
		t.Fatalf("Failed to unmarshal JSON data: %v", err)
	}

	// Validate MediaUuid format (should be UUID-like)
	if len(mediaRequest.MediaUuid) != 36 {
		t.Errorf("MediaUuid should be 36 characters long, got %d", len(mediaRequest.MediaUuid))
	}

	if !strings.Contains(mediaRequest.MediaUuid, "-") {
		t.Error("MediaUuid should contain hyphens in UUID format")
	}

	// Validate UserId format
	if !strings.HasPrefix(mediaRequest.UserId, "user_") {
		t.Error("UserId should start with 'user_'")
	}

	// Validate MediaType is valid
	validTypes := []MediaType{MediaType_IMAGE, MediaType_VIDEO, MediaType_AUDIO}
	validType := false
	for _, vt := range validTypes {
		if mediaRequest.MediaType == vt {
			validType = true
			break
		}
	}
	if !validType {
		t.Errorf("MediaType should be one of the valid types, got %v", mediaRequest.MediaType)
	}

	// Validate ProcessingOptions
	if mediaRequest.Options == nil {
		t.Fatal("Options should not be nil")
	}

	if mediaRequest.Options.Quality == "" {
		t.Error("Options.Quality should not be empty")
	}

	if mediaRequest.Options.Format == "" {
		t.Error("Options.Format should not be empty")
	}

	if len(mediaRequest.Options.Tags) == 0 {
		t.Error("Options.Tags should not be empty")
	}

	// Validate timestamp
	if mediaRequest.Timestamp == 0 {
		t.Error("Timestamp should not be zero")
	}
}

func TestProtobufExampleFunction_ErrorHandling(t *testing.T) {
	// Test with invalid URL to ensure error handling works
	fn := NewProtobufExampleFunction("://invalid-url")

	_, err := fn.GenerateRequest()
	if err == nil {
		t.Error("GenerateRequest() should return error for invalid URL")
	}

	if !strings.Contains(err.Error(), "failed to create HTTP request") {
		t.Errorf("GenerateRequest() error should mention HTTP request creation failure, got: %v", err)
	}
}

func TestProtobufExampleFunction_MediaTypeValues(t *testing.T) {
	fn := NewProtobufExampleFunction("http://example.com/api/media")

	// Generate multiple requests to check different media types
	mediaTypesFound := make(map[MediaType]bool)

	for i := 0; i < 20; i++ {
		req, err := fn.GenerateRequest()
		if err != nil {
			t.Fatalf("GenerateRequest() error = %v", err)
		}

		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatalf("Failed to read request body: %v", err)
		}

		var mediaRequest MediaRequest
		if err := json.Unmarshal(bodyBytes, &mediaRequest); err != nil {
			t.Fatalf("Failed to unmarshal JSON data: %v", err)
		}

		mediaTypesFound[mediaRequest.MediaType] = true
	}

	// Should have found at least 2 different media types in 20 requests
	if len(mediaTypesFound) < 2 {
		t.Error("Should generate different MediaType values across multiple requests")
	}
}
