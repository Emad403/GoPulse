package main

import (
	"net/http"
)

// SimpleGetFunction demonstrates a basic GET request function
// This function creates simple GET requests with custom headers

func GenerateRequest() (*http.Request, error) {
	req, err := http.NewRequest("GET", "", nil)
	if err != nil {
		return nil, err
	}

	// Add custom headers
	req.Header.Set("User-Agent", "Go-Load-Tester/1.0")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Test-Type", "simple-get")

	return req, nil
}

func GetMetadata() map[string]interface{} {
	return map[string]interface{}{
		"name":        "simple_get",
		"description": "Simple GET request with custom headers",
		"method":      "GET",
		"contentType": "",
		"author":      "Go Load Tester",
		"version":     "1.0",
	}
}
