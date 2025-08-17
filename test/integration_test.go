package test

import (
	"bytes"
	"encoding/json"
	"golang-load-tester/internal"
	"golang-load-tester/internal/server"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// TestEndToEndLoadTestWorkflow tests the complete load test execution workflow
func TestEndToEndLoadTestWorkflow(t *testing.T) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Test configuration
	config := internal.TestConfig{
		Duration:          5 * time.Second,
		RequestsPerSecond: 10,
		RampUpSpeed:       2,
		RampUpInterval:    1 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         testServer.URL + "/api/test/ping", // Use a test endpoint
	}

	// Step 1: Start a load test
	configJSON, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("Failed to marshal config: %v", err)
	}

	resp, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start test: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status 200, got %d: %s", resp.StatusCode, string(body))
	}

	// Step 2: Check test status
	time.Sleep(1 * time.Second) // Let test run for a bit

	statusResp, err := http.Get(testServer.URL + "/api/test/status")
	if err != nil {
		t.Fatalf("Failed to get status: %v", err)
	}
	defer statusResp.Body.Close()

	if statusResp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", statusResp.StatusCode)
	}

	var status internal.TestStatus
	if err := json.NewDecoder(statusResp.Body).Decode(&status); err != nil {
		t.Fatalf("Failed to decode status: %v", err)
	}

	if !status.IsRunning {
		t.Error("Test should be running")
	}

	// Step 3: Wait for test to complete or stop it
	time.Sleep(2 * time.Second)

	stopResp, err := http.Post(testServer.URL+"/api/test/stop", "application/json", nil)
	if err != nil {
		t.Fatalf("Failed to stop test: %v", err)
	}
	defer stopResp.Body.Close()

	if stopResp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", stopResp.StatusCode)
	}

	// Step 4: Get final results
	time.Sleep(500 * time.Millisecond) // Allow time for cleanup

	resultsResp, err := http.Get(testServer.URL + "/api/test/results")
	if err != nil {
		t.Fatalf("Failed to get results: %v", err)
	}
	defer resultsResp.Body.Close()

	if resultsResp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resultsResp.StatusCode)
	}

	var results internal.TestResults
	if err := json.NewDecoder(resultsResp.Body).Decode(&results); err != nil {
		t.Fatalf("Failed to decode results: %v", err)
	}

	// Validate results
	if results.TotalRequests == 0 {
		t.Error("Expected some requests to be made")
	}

	if results.OverallMetrics.AvgResponseTime == 0 {
		t.Error("Expected non-zero average response time")
	}
}

// TestWebSocketRealTimeUpdates tests WebSocket communication for real-time metrics
func TestWebSocketRealTimeUpdates(t *testing.T) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Connect to WebSocket
	wsURL := "ws" + strings.TrimPrefix(testServer.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer conn.Close()

	// Set up message tracking
	metricsReceived := false
	statusReceived := false
	messageCount := 0

	// Start a test to generate WebSocket messages
	config := internal.TestConfig{
		Duration:          3 * time.Second,
		RequestsPerSecond: 5,
		RampUpSpeed:       1,
		RampUpInterval:    1 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         testServer.URL + "/api/test/ping",
	}

	configJSON, _ := json.Marshal(config)
	go func() {
		time.Sleep(500 * time.Millisecond) // Let WebSocket connect first
		http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	}()

	// Read WebSocket messages
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))

	for messageCount < 10 { // Limit to prevent infinite loop
		_, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		msgType, ok := msg["type"].(string)
		if !ok {
			continue
		}

		switch msgType {
		case "metrics":
			metricsReceived = true
		case "status":
			statusReceived = true
		case "ping":
			// Ignore ping messages
			continue
		}

		messageCount++

		// Break if we received both message types
		if metricsReceived && statusReceived {
			break
		}
	}

	if !metricsReceived {
		t.Error("Did not receive metrics updates via WebSocket")
	}

	if !statusReceived {
		t.Error("Did not receive status updates via WebSocket")
	}
}

// TestFileUploadAndCompilation tests custom function upload and compilation
func TestFileUploadAndCompilation(t *testing.T) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Create a simple test function
	testFunction := `package main

import (
	"bytes"
	"net/http"
	"time"
)

func GenerateRequest() (*http.Request, error) {
	req, err := http.NewRequest("GET", "http://example.com/test", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Test-Function", "true")
	return req, nil
}

func GetMetadata() map[string]interface{} {
	return map[string]interface{}{
		"name": "test_function",
		"description": "A test function for integration testing",
		"method": "GET",
		"contentType": "application/json",
	}
}
`

	// Create multipart form
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add file field
	fileWriter, err := writer.CreateFormFile("function", "test_function.go")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}

	if _, err := fileWriter.Write([]byte(testFunction)); err != nil {
		t.Fatalf("Failed to write file content: %v", err)
	}

	writer.Close()

	// Upload the function
	req, err := http.NewRequest("POST", testServer.URL+"/api/upload/function", &buf)
	if err != nil {
		t.Fatalf("Failed to create upload request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to upload function: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status 200, got %d: %s", resp.StatusCode, string(body))
	}

	// Verify the response
	var uploadResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
		t.Fatalf("Failed to decode upload response: %v", err)
	}

	if uploadResp["status"] != "success" {
		t.Errorf("Expected success status, got %v", uploadResp["status"])
	}
}

// TestLoadTesterPerformance tests the performance of the load tester itself
func TestLoadTesterPerformance(t *testing.T) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Create a target server for load testing
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate some processing time
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}))
	defer targetServer.Close()

	// Test high RPS configuration
	config := internal.TestConfig{
		Duration:          5 * time.Second,
		RequestsPerSecond: 100, // High RPS to test performance
		RampUpSpeed:       20,
		RampUpInterval:    500 * time.Millisecond,
		MetricInterval:    500 * time.Millisecond,
		TargetURL:         targetServer.URL,
	}

	startTime := time.Now()

	// Start the test
	configJSON, _ := json.Marshal(config)
	resp, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start performance test: %v", err)
	}
	resp.Body.Close()

	// Wait for test to complete
	time.Sleep(6 * time.Second)

	// Get results
	resultsResp, err := http.Get(testServer.URL + "/api/test/results")
	if err != nil {
		t.Fatalf("Failed to get performance test results: %v", err)
	}
	defer resultsResp.Body.Close()

	var results internal.TestResults
	if err := json.NewDecoder(resultsResp.Body).Decode(&results); err != nil {
		t.Fatalf("Failed to decode performance test results: %v", err)
	}

	testDuration := time.Since(startTime)

	// Performance assertions
	expectedMinRequests := 400 // At least 80% of expected requests (500)
	if results.TotalRequests < expectedMinRequests {
		t.Errorf("Performance test: expected at least %d requests, got %d", expectedMinRequests, results.TotalRequests)
	}

	// Test should complete within reasonable time (allowing some overhead)
	maxExpectedDuration := 8 * time.Second
	if testDuration > maxExpectedDuration {
		t.Errorf("Performance test took too long: %v, expected less than %v", testDuration, maxExpectedDuration)
	}

	// Success rate should be high
	if results.OverallMetrics.SuccessRate < 95.0 {
		t.Errorf("Performance test: expected success rate >= 95%%, got %.2f%%", results.OverallMetrics.SuccessRate)
	}

	t.Logf("Performance test completed: %d requests in %v (%.2f%% success rate)",
		results.TotalRequests, testDuration, results.OverallMetrics.SuccessRate)
}

// TestConcurrentTests tests that multiple test requests are handled properly
func TestConcurrentTests(t *testing.T) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	config := internal.TestConfig{
		Duration:          2 * time.Second,
		RequestsPerSecond: 5,
		RampUpSpeed:       1,
		RampUpInterval:    1 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         testServer.URL + "/api/test/ping",
	}

	configJSON, _ := json.Marshal(config)

	// Start first test
	resp1, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start first test: %v", err)
	}
	defer resp1.Body.Close()

	if resp1.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200 for first test, got %d", resp1.StatusCode)
	}

	// Try to start second test (should fail)
	resp2, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to attempt second test: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode == http.StatusOK {
		t.Error("Second test should not be allowed to start while first is running")
	}

	// Wait for first test to complete
	time.Sleep(3 * time.Second)

	// Now second test should be allowed
	resp3, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start test after first completed: %v", err)
	}
	defer resp3.Body.Close()

	if resp3.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200 for test after first completed, got %d", resp3.StatusCode)
	}

	// Clean up
	http.Post(testServer.URL+"/api/test/stop", "application/json", nil)
}

// TestErrorHandlingWorkflow tests error scenarios in the complete workflow
func TestErrorHandlingWorkflow(t *testing.T) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Test 1: Invalid configuration
	invalidConfig := map[string]interface{}{
		"duration":          "invalid",
		"requestsPerSecond": -1,
		"targetURL":         "",
	}

	configJSON, _ := json.Marshal(invalidConfig)
	resp, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to send invalid config: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		t.Error("Invalid configuration should not be accepted")
	}

	// Test 2: Stop test when none is running
	stopResp, err := http.Post(testServer.URL+"/api/test/stop", "application/json", nil)
	if err != nil {
		t.Fatalf("Failed to stop non-existent test: %v", err)
	}
	defer stopResp.Body.Close()

	// Should handle gracefully (either 200 or appropriate error status)
	if stopResp.StatusCode != http.StatusOK && stopResp.StatusCode != http.StatusBadRequest {
		t.Errorf("Unexpected status when stopping non-existent test: %d", stopResp.StatusCode)
	}

	// Test 3: Invalid target URL
	invalidURLConfig := internal.TestConfig{
		Duration:          2 * time.Second,
		RequestsPerSecond: 5,
		RampUpSpeed:       1,
		RampUpInterval:    1 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         "invalid-url",
	}

	configJSON, _ = json.Marshal(invalidURLConfig)
	resp, err = http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to send invalid URL config: %v", err)
	}
	defer resp.Body.Close()

	// Should either reject the config or handle the error gracefully during execution
	if resp.StatusCode == http.StatusOK {
		// If accepted, wait a bit and check that errors are handled
		time.Sleep(1 * time.Second)

		resultsResp, err := http.Get(testServer.URL + "/api/test/results")
		if err != nil {
			t.Fatalf("Failed to get results after invalid URL test: %v", err)
		}
		defer resultsResp.Body.Close()

		var results internal.TestResults
		if err := json.NewDecoder(resultsResp.Body).Decode(&results); err == nil {
			// Should have recorded errors
			if results.FailedRequests == 0 && results.TotalRequests > 0 {
				t.Error("Expected failed requests for invalid URL, but got none")
			}
		}
	}
}
