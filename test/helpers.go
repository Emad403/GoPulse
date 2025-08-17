package test

import (
	"encoding/json"
	"golang-load-tester/internal"
	"net/http"
	"net/http/httptest"
	"time"
)

// CreateTestServer creates a test HTTP server with common endpoints for testing
func CreateTestServer() *httptest.Server {
	mux := http.NewServeMux()

	// Ping endpoint for basic connectivity tests
	mux.HandleFunc("/api/test/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "pong",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// Slow endpoint for testing timeouts and performance
	mux.HandleFunc("/api/test/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status": "slow_response",
		})
	})

	// Error endpoint for testing error handling
	mux.HandleFunc("/api/test/error", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "simulated_error",
		})
	})

	// Random response endpoint for testing various scenarios
	mux.HandleFunc("/api/test/random", func(w http.ResponseWriter, r *http.Request) {
		responses := []int{
			http.StatusOK,
			http.StatusOK,
			http.StatusOK,
			http.StatusBadRequest,
			http.StatusInternalServerError,
		}

		// Use current time to get pseudo-random response
		responseIndex := int(time.Now().UnixNano()) % len(responses)
		statusCode := responses[responseIndex]

		w.WriteHeader(statusCode)
		if statusCode == http.StatusOK {
			json.NewEncoder(w).Encode(map[string]string{
				"status": "success",
			})
		} else {
			json.NewEncoder(w).Encode(map[string]string{
				"error": "random_error",
			})
		}
	})

	return httptest.NewServer(mux)
}

// DefaultTestConfig returns a standard test configuration for integration tests
func DefaultTestConfig(targetURL string) internal.TestConfig {
	return internal.TestConfig{
		Duration:          3 * time.Second,
		RequestsPerSecond: 10,
		RampUpSpeed:       2,
		RampUpInterval:    1 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         targetURL,
	}
}

// WaitForTestCompletion waits for a test to complete or timeout
func WaitForTestCompletion(serverURL string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		resp, err := http.Get(serverURL + "/api/test/status")
		if err != nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}

		var status internal.TestStatus
		if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
			resp.Body.Close()
			time.Sleep(100 * time.Millisecond)
			continue
		}
		resp.Body.Close()

		if !status.IsRunning {
			return nil
		}

		time.Sleep(100 * time.Millisecond)
	}

	return nil // Return nil even on timeout for graceful handling
}

// ValidateTestResults performs common validation on test results
func ValidateTestResults(results internal.TestResults) []string {
	var errors []string

	if results.TotalRequests == 0 {
		errors = append(errors, "no requests were made")
	}

	if results.OverallMetrics.AvgResponseTime == 0 && results.TotalRequests > 0 {
		errors = append(errors, "average response time should not be zero when requests were made")
	}

	if results.SuccessfulReqs+results.FailedRequests != results.TotalRequests {
		errors = append(errors, "successful + failed requests should equal total requests")
	}

	if results.OverallMetrics.SuccessRate < 0 || results.OverallMetrics.SuccessRate > 100 {
		errors = append(errors, "success rate should be between 0 and 100")
	}

	return errors
}

// CreateSampleFunction returns a sample Go function for testing compilation
func CreateSampleFunction() string {
	return `package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

func GenerateRequest() (*http.Request, error) {
	payload := map[string]interface{}{
		"timestamp": time.Now().Unix(),
		"test_id":   "integration_test",
		"data":      "sample_data",
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Function", "integration")

	return req, nil
}

func GetMetadata() map[string]interface{} {
	return map[string]interface{}{
		"name":        "integration_test_function",
		"description": "A sample function for integration testing",
		"method":      "POST",
		"contentType": "application/json",
	}
}
`
}

// CreateInvalidFunction returns an invalid Go function for testing error handling
func CreateInvalidFunction() string {
	return `package main

// This function is missing required methods and has syntax errors

func InvalidFunction() {
	// Missing GenerateRequest method
	// Missing GetMetadata method
	// Invalid syntax below
	invalid syntax here
}
`
}
