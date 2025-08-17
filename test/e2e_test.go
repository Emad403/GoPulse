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

// TestCompleteApplicationWorkflow tests the entire application from start to finish
func TestCompleteApplicationWorkflow(t *testing.T) {
	// Step 1: Initialize the application server
	srv := server.NewServer()
	appServer := httptest.NewServer(srv.GetHandler())
	defer appServer.Close()

	// Step 2: Create a target server for load testing
	targetServer := CreateTestServer()
	defer targetServer.Close()

	t.Log("Step 1: Testing static file serving")
	// Test that static files are served
	resp, err := http.Get(appServer.URL + "/")
	if err != nil {
		t.Fatalf("Failed to get index page: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200 for index page, got %d", resp.StatusCode)
	}

	t.Log("Step 2: Testing WebSocket connection")
	// Test WebSocket connection
	wsURL := "ws" + strings.TrimPrefix(appServer.URL, "http") + "/ws"
	wsConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer wsConn.Close()

	// Set up WebSocket message tracking
	wsMessages := make(chan map[string]interface{}, 10)
	go func() {
		for {
			_, message, err := wsConn.ReadMessage()
			if err != nil {
				return
			}

			var msg map[string]interface{}
			if json.Unmarshal(message, &msg) == nil {
				select {
				case wsMessages <- msg:
				default:
					// Channel full, skip message
				}
			}
		}
	}()

	t.Log("Step 3: Testing custom function upload")
	// Test custom function upload
	testFunction := CreateSampleFunction()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	fileWriter, err := writer.CreateFormFile("function", "test_function.go")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}
	fileWriter.Write([]byte(testFunction))
	writer.Close()

	uploadReq, err := http.NewRequest("POST", appServer.URL+"/api/upload/function", &buf)
	if err != nil {
		t.Fatalf("Failed to create upload request: %v", err)
	}
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())

	uploadResp, err := http.DefaultClient.Do(uploadReq)
	if err != nil {
		t.Fatalf("Failed to upload function: %v", err)
	}
	defer uploadResp.Body.Close()

	if uploadResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(uploadResp.Body)
		t.Fatalf("Function upload failed with status %d: %s", uploadResp.StatusCode, string(body))
	}

	t.Log("Step 4: Testing load test configuration and execution")
	// Test load test execution with uploaded function
	config := internal.TestConfig{
		Duration:          5 * time.Second,
		RequestsPerSecond: 20,
		RampUpSpeed:       5,
		RampUpInterval:    1 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         targetServer.URL + "/api/test/ping",
	}

	configJSON, _ := json.Marshal(config)
	startResp, err := http.Post(appServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start load test: %v", err)
	}
	defer startResp.Body.Close()

	if startResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(startResp.Body)
		t.Fatalf("Load test start failed with status %d: %s", startResp.StatusCode, string(body))
	}

	t.Log("Step 5: Monitoring test execution via WebSocket")
	// Monitor test execution via WebSocket
	metricsReceived := false
	statusReceived := false

	timeout := time.After(8 * time.Second)
	for !metricsReceived || !statusReceived {
		select {
		case msg := <-wsMessages:
			msgType, ok := msg["type"].(string)
			if !ok {
				continue
			}

			switch msgType {
			case "metrics":
				metricsReceived = true
				t.Log("Received metrics update via WebSocket")
			case "status":
				statusReceived = true
				t.Log("Received status update via WebSocket")
			}

		case <-timeout:
			if !metricsReceived {
				t.Error("Did not receive metrics updates via WebSocket")
			}
			if !statusReceived {
				t.Error("Did not receive status updates via WebSocket")
			}
			goto continueTest
		}
	}

continueTest:
	t.Log("Step 6: Testing API status endpoint during execution")
	// Test status endpoint during execution
	statusResp, err := http.Get(appServer.URL + "/api/test/status")
	if err != nil {
		t.Fatalf("Failed to get test status: %v", err)
	}
	defer statusResp.Body.Close()

	var status internal.TestStatus
	if err := json.NewDecoder(statusResp.Body).Decode(&status); err != nil {
		t.Fatalf("Failed to decode test status: %v", err)
	}

	if !status.IsRunning {
		t.Error("Test should be running when checked via status endpoint")
	}

	t.Log("Step 7: Waiting for test completion")
	// Wait for test to complete
	WaitForTestCompletion(appServer.URL, 10*time.Second)

	t.Log("Step 8: Retrieving and validating final results")
	// Get final results
	resultsResp, err := http.Get(appServer.URL + "/api/test/results")
	if err != nil {
		t.Fatalf("Failed to get test results: %v", err)
	}
	defer resultsResp.Body.Close()

	var results internal.TestResults
	if err := json.NewDecoder(resultsResp.Body).Decode(&results); err != nil {
		t.Fatalf("Failed to decode test results: %v", err)
	}

	// Validate results
	validationErrors := ValidateTestResults(results)
	if len(validationErrors) > 0 {
		t.Errorf("Test results validation failed: %v", validationErrors)
	}

	// Additional specific validations
	if results.TotalRequests < 50 {
		t.Errorf("Expected at least 50 requests, got %d", results.TotalRequests)
	}

	if results.OverallMetrics.SuccessRate < 80.0 {
		t.Errorf("Expected success rate >= 80%%, got %.2f%%", results.OverallMetrics.SuccessRate)
	}

	t.Log("Step 9: Testing test restart capability")
	// Test that we can start another test after completion
	config.Duration = 2 * time.Second
	configJSON, _ = json.Marshal(config)

	restartResp, err := http.Post(appServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to restart test: %v", err)
	}
	defer restartResp.Body.Close()

	if restartResp.StatusCode != http.StatusOK {
		t.Errorf("Should be able to start new test after previous completion, got status %d", restartResp.StatusCode)
	}

	// Clean up
	time.Sleep(1 * time.Second)
	http.Post(appServer.URL+"/api/test/stop", "application/json", nil)

	t.Log("Complete application workflow test passed successfully")
}

// TestErrorRecoveryWorkflow tests how the application handles and recovers from errors
func TestErrorRecoveryWorkflow(t *testing.T) {
	srv := server.NewServer()
	appServer := httptest.NewServer(srv.GetHandler())
	defer appServer.Close()

	// Create a target server that returns errors
	errorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "server_error"}`))
	}))
	defer errorServer.Close()

	t.Log("Testing error handling and recovery")

	// Test with error-prone target
	config := internal.TestConfig{
		Duration:          3 * time.Second,
		RequestsPerSecond: 10,
		RampUpSpeed:       2,
		RampUpInterval:    1 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         errorServer.URL,
	}

	configJSON, _ := json.Marshal(config)
	resp, err := http.Post(appServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start error test: %v", err)
	}
	defer resp.Body.Close()

	// Wait for test to complete
	time.Sleep(5 * time.Second)

	// Get results
	resultsResp, err := http.Get(appServer.URL + "/api/test/results")
	if err != nil {
		t.Fatalf("Failed to get error test results: %v", err)
	}
	defer resultsResp.Body.Close()

	var results internal.TestResults
	if err := json.NewDecoder(resultsResp.Body).Decode(&results); err != nil {
		t.Fatalf("Failed to decode error test results: %v", err)
	}

	// Should have recorded the errors properly
	if results.FailedRequests == 0 {
		t.Error("Expected failed requests when targeting error server")
	}

	if results.OverallMetrics.SuccessRate > 10.0 {
		t.Errorf("Expected low success rate with error server, got %.2f%%", results.OverallMetrics.SuccessRate)
	}

	// Application should still be functional after handling errors
	statusResp, err := http.Get(appServer.URL + "/api/test/status")
	if err != nil {
		t.Fatalf("Application should be responsive after error test: %v", err)
	}
	defer statusResp.Body.Close()

	if statusResp.StatusCode != http.StatusOK {
		t.Error("Application should be healthy after handling request errors")
	}

	t.Log("Error recovery workflow test passed")
}

// TestHighVolumeDataHandling tests the application with high-volume data scenarios
func TestHighVolumeDataHandling(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping high volume test in short mode")
	}

	srv := server.NewServer()
	appServer := httptest.NewServer(srv.GetHandler())
	defer appServer.Close()

	targetServer := CreateTestServer()
	defer targetServer.Close()

	t.Log("Testing high-volume data handling")

	// Test with high request volume
	config := internal.TestConfig{
		Duration:          10 * time.Second,
		RequestsPerSecond: 300,
		RampUpSpeed:       60,
		RampUpInterval:    500 * time.Millisecond,
		MetricInterval:    200 * time.Millisecond, // Frequent metric updates
		TargetURL:         targetServer.URL + "/api/test/ping",
	}

	configJSON, _ := json.Marshal(config)
	resp, err := http.Post(appServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start high volume test: %v", err)
	}
	defer resp.Body.Close()

	// Monitor during execution
	for i := 0; i < 20; i++ {
		time.Sleep(500 * time.Millisecond)

		statusResp, err := http.Get(appServer.URL + "/api/test/status")
		if err != nil {
			t.Errorf("Failed to get status during high volume test (iteration %d): %v", i, err)
			continue
		}
		statusResp.Body.Close()

		if statusResp.StatusCode != http.StatusOK {
			t.Errorf("Status endpoint returned %d during high volume test", statusResp.StatusCode)
		}
	}

	// Wait for completion
	time.Sleep(2 * time.Second)

	// Get final results
	resultsResp, err := http.Get(appServer.URL + "/api/test/results")
	if err != nil {
		t.Fatalf("Failed to get high volume test results: %v", err)
	}
	defer resultsResp.Body.Close()

	var results internal.TestResults
	if err := json.NewDecoder(resultsResp.Body).Decode(&results); err != nil {
		t.Fatalf("Failed to decode high volume test results: %v", err)
	}

	// Should have handled a significant number of requests
	expectedMinRequests := 2000
	if results.TotalRequests < expectedMinRequests {
		t.Errorf("High volume test: expected at least %d requests, got %d", expectedMinRequests, results.TotalRequests)
	}

	// Success rate should still be reasonable
	if results.OverallMetrics.SuccessRate < 70.0 {
		t.Errorf("High volume test: success rate too low: %.2f%%", results.OverallMetrics.SuccessRate)
	}

	t.Logf("High volume test completed: %d requests, %.2f%% success rate",
		results.TotalRequests, results.OverallMetrics.SuccessRate)
}
