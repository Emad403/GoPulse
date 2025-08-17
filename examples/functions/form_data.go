package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"mime/multipart"
	"net/http"
	"time"
)

// FormDataFunction demonstrates creating multipart form data requests
// Useful for testing file uploads and form submissions

func GenerateRequest() (*http.Request, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add form fields
	writer.WriteField("username", fmt.Sprintf("testuser_%d", rand.Intn(1000)))
	writer.WriteField("email", fmt.Sprintf("test%d@example.com", rand.Intn(1000)))
	writer.WriteField("action", "form_submission")
	writer.WriteField("timestamp", fmt.Sprintf("%d", time.Now().Unix()))
	writer.WriteField("session_id", fmt.Sprintf("sess_%d", rand.Intn(100000)))

	// Add a "file" field with sample content
	fileWriter, err := writer.CreateFormFile("upload", "test_file.txt")
	if err != nil {
		return nil, err
	}

	sampleContent := fmt.Sprintf("Sample file content generated at %s\nRandom data: %f\nTest ID: %d",
		time.Now().Format(time.RFC3339), rand.Float64(), rand.Intn(10000))

	if _, err := fileWriter.Write([]byte(sampleContent)); err != nil {
		return nil, err
	}

	// Add additional metadata
	writer.WriteField("file_size", fmt.Sprintf("%d", len(sampleContent)))
	writer.WriteField("content_type", "text/plain")

	writer.Close()

	// Create POST request
	req, err := http.NewRequest("POST", "", &buf)
	if err != nil {
		return nil, err
	}

	// Set content type with boundary
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-Test-Function", "form-data")
	req.Header.Set("User-Agent", "Go-Load-Tester-FormData/1.0")

	return req, nil
}

func GetMetadata() map[string]interface{} {
	return map[string]interface{}{
		"name":        "form_data",
		"description": "Generates multipart form data requests with file uploads",
		"method":      "POST",
		"contentType": "multipart/form-data",
		"author":      "Go Load Tester",
		"version":     "1.0",
		"features": []string{
			"Multipart form data",
			"File upload simulation",
			"Random form fields",
			"Dynamic content generation",
		},
	}
}
