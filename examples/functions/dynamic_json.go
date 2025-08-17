package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// DynamicJSONFunction demonstrates creating dynamic JSON payloads
// Each request will have unique data including timestamps and random values

func GenerateRequest() (*http.Request, error) {
	// Create dynamic payload with random data
	payload := map[string]interface{}{
		"timestamp": time.Now().Unix(),
		"requestId": fmt.Sprintf("req_%d_%d", time.Now().UnixNano(), rand.Intn(10000)),
		"user": map[string]interface{}{
			"id":       rand.Intn(100000),
			"username": fmt.Sprintf("user_%d", rand.Intn(1000)),
			"email":    fmt.Sprintf("user%d@example.com", rand.Intn(1000)),
		},
		"action": "load_test",
		"data": map[string]interface{}{
			"randomValue":  rand.Float64() * 100,
			"randomString": generateRandomString(10),
			"category":     selectRandomCategory(),
			"metadata": map[string]interface{}{
				"source":    "go-load-tester",
				"timestamp": time.Now().Format(time.RFC3339),
				"version":   "1.0",
			},
		},
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// Create POST request
	req, err := http.NewRequest("POST", "", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", payload["requestId"].(string))
	req.Header.Set("X-Test-Function", "dynamic-json")
	req.Header.Set("User-Agent", "Go-Load-Tester-Dynamic/1.0")

	return req, nil
}

func GetMetadata() map[string]interface{} {
	return map[string]interface{}{
		"name":        "dynamic_json",
		"description": "Generates dynamic JSON payloads with random data for each request",
		"method":      "POST",
		"contentType": "application/json",
		"author":      "Go Load Tester",
		"version":     "1.0",
		"features": []string{
			"Random user data",
			"Unique request IDs",
			"Timestamps",
			"Nested objects",
			"Dynamic values",
		},
	}
}

// Helper function to generate random strings
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

// Helper function to select random categories
func selectRandomCategory() string {
	categories := []string{
		"electronics",
		"clothing",
		"books",
		"home",
		"sports",
		"automotive",
		"health",
		"beauty",
		"toys",
		"food",
	}
	return categories[rand.Intn(len(categories))]
}
