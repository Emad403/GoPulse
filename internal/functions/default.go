package functions

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"golang-load-tester/internal"
)

// DefaultHTTPFunction implements a simple GET/POST request function
type DefaultHTTPFunction struct {
	targetURL   string
	method      string
	contentType string
}

// NewDefaultHTTPFunction creates a new default HTTP request function
func NewDefaultHTTPFunction(targetURL, method string) *DefaultHTTPFunction {
	contentType := "application/json"
	if method == "GET" {
		contentType = ""
	}

	return &DefaultHTTPFunction{
		targetURL:   targetURL,
		method:      method,
		contentType: contentType,
	}
}

// GenerateRequest creates an HTTP request with optional JSON payload
func (d *DefaultHTTPFunction) GenerateRequest() (*http.Request, error) {
	var req *http.Request
	var err error

	switch d.method {
	case "GET":
		req, err = http.NewRequest("GET", d.targetURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create GET request: %w", err)
		}

	case "POST":
		payload := d.generateJSONPayload()
		jsonData, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal JSON payload: %w", err)
		}

		req, err = http.NewRequest("POST", d.targetURL, bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("failed to create POST request: %w", err)
		}

		req.Header.Set("Content-Type", d.contentType)

	default:
		return nil, fmt.Errorf("unsupported HTTP method: %s", d.method)
	}

	// Add common headers
	req.Header.Set("User-Agent", "Go-Load-Tester/1.0")
	req.Header.Set("Accept", "application/json")

	return req, nil
}

// GetMetadata returns metadata about this request function
func (d *DefaultHTTPFunction) GetMetadata() internal.FunctionMetadata {
	description := fmt.Sprintf("Default %s request function", d.method)
	if d.method == "POST" {
		description += " with JSON payload"
	}

	return internal.FunctionMetadata{
		Name:        fmt.Sprintf("Default%sFunction", d.method),
		Description: description,
		HTTPMethod:  d.method,
		ContentType: d.contentType,
	}
}

// generateJSONPayload creates a simple JSON payload with randomized data
func (d *DefaultHTTPFunction) generateJSONPayload() map[string]interface{} {
	// Seed random number generator
	rand.Seed(time.Now().UnixNano())

	return map[string]interface{}{
		"id":        rand.Intn(10000),
		"timestamp": time.Now().Unix(),
		"message":   fmt.Sprintf("Test message %d", rand.Intn(1000)),
		"data": map[string]interface{}{
			"value":  rand.Float64() * 100,
			"active": rand.Intn(2) == 1,
			"tags":   []string{"test", "load", "performance"},
		},
	}
}
