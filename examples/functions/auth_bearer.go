package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// AuthBearerFunction demonstrates authenticated requests with Bearer tokens
// Useful for testing APIs that require authentication

func GenerateRequest() (*http.Request, error) {
	// Create payload for authenticated request
	payload := map[string]interface{}{
		"action":    "authenticated_action",
		"timestamp": time.Now().Unix(),
		"userId":    rand.Intn(10000),
		"data": map[string]interface{}{
			"operation": "test_operation",
			"value":     rand.Float64() * 1000,
			"metadata": map[string]string{
				"client":  "go-load-tester",
				"version": "1.0",
			},
		},
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	// Set authentication header
	// In a real scenario, you might generate or rotate tokens
	token := generateMockToken()
	req.Header.Set("Authorization", "Bearer "+token)

	// Set other headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Version", "v1")
	req.Header.Set("X-Client-ID", fmt.Sprintf("client_%d", rand.Intn(100)))
	req.Header.Set("User-Agent", "Go-Load-Tester-Auth/1.0")

	return req, nil
}

func GetMetadata() map[string]interface{} {
	return map[string]interface{}{
		"name":        "auth_bearer",
		"description": "Authenticated requests using Bearer tokens",
		"method":      "POST",
		"contentType": "application/json",
		"author":      "Go Load Tester",
		"version":     "1.0",
		"features": []string{
			"Bearer token authentication",
			"API versioning headers",
			"Client identification",
			"Authenticated payloads",
		},
		"notes": "Replace generateMockToken() with real token generation logic",
	}
}

// generateMockToken creates a mock JWT-like token for testing
// In production, replace this with real token generation/retrieval
func generateMockToken() string {
	// Mock JWT structure: header.payload.signature
	header := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"

	// Create a mock payload with current timestamp
	payload := fmt.Sprintf("eyJ1c2VyX2lkIjolZCwidGltZXN0YW1wIjolZCwiZXhwIjolZH0",
		rand.Intn(10000), time.Now().Unix(), time.Now().Add(time.Hour).Unix())

	// Mock signature
	signature := fmt.Sprintf("mock_signature_%d", rand.Intn(100000))

	return fmt.Sprintf("%s.%s.%s", header, payload, signature)
}
