package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"golang-load-tester/internal"
	"golang-load-tester/internal/server"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/gorilla/websocket"
)

// TestLoadTesterMemoryUsage tests memory usage under high load
func TestLoadTesterMemoryUsage(t *testing.T) {
	// Force garbage collection before test
	runtime.GC()
	var memBefore runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Create target server
	targetServer := CreateTestServer()
	defer targetServer.Close()

	// Run high-load test
	config := internal.TestConfig{
		Duration:          10 * time.Second,
		RequestsPerSecond: 200,
		RampUpSpeed:       50,
		RampUpInterval:    500 * time.Millisecond,
		MetricInterval:    500 * time.Millisecond,
		TargetURL:         targetServer.URL + "/api/test/ping",
	}

	configJSON, _ := json.Marshal(config)
	resp, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start memory test: %v", err)
	}
	resp.Body.Close()

	// Wait for test to complete
	time.Sleep(12 * time.Second)

	// Force garbage collection after test
	runtime.GC()
	var memAfter runtime.MemStats
	runtime.ReadMemStats(&memAfter)

	// Check memory usage
	memoryIncrease := memAfter.Alloc - memBefore.Alloc
	maxAcceptableIncrease := uint64(50 * 1024 * 1024) // 50MB

	if memoryIncrease > maxAcceptableIncrease {
		t.Errorf("Memory usage increased by %d bytes, expected less than %d bytes",
			memoryIncrease, maxAcceptableIncrease)
	}

	t.Logf("Memory usage: before=%d, after=%d, increase=%d bytes",
		memBefore.Alloc, memAfter.Alloc, memoryIncrease)
}

// TestLoadTesterConcurrency tests concurrent request handling
func TestLoadTesterConcurrency(t *testing.T) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Create target server with controlled response time
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond) // Simulate processing time
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}))
	defer targetServer.Close()

	// Test configuration for high concurrency
	config := internal.TestConfig{
		Duration:          5 * time.Second,
		RequestsPerSecond: 500, // High RPS to test concurrency
		RampUpSpeed:       100,
		RampUpInterval:    200 * time.Millisecond,
		MetricInterval:    500 * time.Millisecond,
		TargetURL:         targetServer.URL,
	}

	startTime := time.Now()

	configJSON, _ := json.Marshal(config)
	resp, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start concurrency test: %v", err)
	}
	resp.Body.Close()

	// Wait for test to complete
	time.Sleep(7 * time.Second)

	// Get results
	resultsResp, err := http.Get(testServer.URL + "/api/test/results")
	if err != nil {
		t.Fatalf("Failed to get concurrency test results: %v", err)
	}
	defer resultsResp.Body.Close()

	var results internal.TestResults
	if err := json.NewDecoder(resultsResp.Body).Decode(&results); err != nil {
		t.Fatalf("Failed to decode concurrency test results: %v", err)
	}

	testDuration := time.Since(startTime)

	// Validate concurrency performance
	expectedMinRequests := 2000 // At least 80% of expected (2500)
	if results.TotalRequests < expectedMinRequests {
		t.Errorf("Concurrency test: expected at least %d requests, got %d",
			expectedMinRequests, results.TotalRequests)
	}

	// Success rate should remain high even under high concurrency
	if results.OverallMetrics.SuccessRate < 90.0 {
		t.Errorf("Concurrency test: expected success rate >= 90%%, got %.2f%%",
			results.OverallMetrics.SuccessRate)
	}

	t.Logf("Concurrency test: %d requests in %v (%.2f%% success rate)",
		results.TotalRequests, testDuration, results.OverallMetrics.SuccessRate)
}

// TestLoadTesterStressTest runs a stress test to find breaking points
func TestLoadTesterStressTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping stress test in short mode")
	}

	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Create target server
	targetServer := CreateTestServer()
	defer targetServer.Close()

	// Gradually increase load to find breaking point
	rpsLevels := []int{100, 300, 500, 800, 1000}

	for _, rps := range rpsLevels {
		t.Run(fmt.Sprintf("RPS_%d", rps), func(t *testing.T) {
			config := internal.TestConfig{
				Duration:          3 * time.Second,
				RequestsPerSecond: rps,
				RampUpSpeed:       rps / 5,
				RampUpInterval:    200 * time.Millisecond,
				MetricInterval:    500 * time.Millisecond,
				TargetURL:         targetServer.URL + "/api/test/ping",
			}

			configJSON, _ := json.Marshal(config)
			resp, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
			if err != nil {
				t.Fatalf("Failed to start stress test at %d RPS: %v", rps, err)
			}
			resp.Body.Close()

			// Wait for test to complete
			time.Sleep(5 * time.Second)

			// Get results
			resultsResp, err := http.Get(testServer.URL + "/api/test/results")
			if err != nil {
				t.Fatalf("Failed to get stress test results at %d RPS: %v", rps, err)
			}
			defer resultsResp.Body.Close()

			var results internal.TestResults
			if err := json.NewDecoder(resultsResp.Body).Decode(&results); err != nil {
				t.Fatalf("Failed to decode stress test results at %d RPS: %v", rps, err)
			}

			// Log performance metrics
			t.Logf("RPS %d: %d requests, %.2f%% success, avg response time: %v",
				rps, results.TotalRequests, results.OverallMetrics.SuccessRate,
				results.OverallMetrics.AvgResponseTime)

			// Basic validation - should handle at least some requests
			if results.TotalRequests == 0 {
				t.Errorf("Stress test at %d RPS: no requests completed", rps)
			}

			// Allow for some degradation at very high RPS
			minSuccessRate := 70.0
			if rps > 800 {
				minSuccessRate = 50.0
			}

			if results.OverallMetrics.SuccessRate < minSuccessRate {
				t.Errorf("Stress test at %d RPS: success rate %.2f%% below minimum %.2f%%",
					rps, results.OverallMetrics.SuccessRate, minSuccessRate)
			}

			// Wait between tests to allow cleanup
			time.Sleep(1 * time.Second)
		})
	}
}

// TestWebSocketPerformance tests WebSocket performance under load
func TestWebSocketPerformance(t *testing.T) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	// Create multiple WebSocket connections
	numConnections := 10
	var wg sync.WaitGroup
	messageCount := make([]int, numConnections)

	for i := 0; i < numConnections; i++ {
		wg.Add(1)
		go func(connIndex int) {
			defer wg.Done()

			wsURL := "ws" + strings.TrimPrefix(testServer.URL, "http") + "/ws"
			conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
			if err != nil {
				t.Errorf("Failed to connect WebSocket %d: %v", connIndex, err)
				return
			}
			defer conn.Close()

			// Count messages received
			conn.SetReadDeadline(time.Now().Add(8 * time.Second))
			for {
				_, _, err := conn.ReadMessage()
				if err != nil {
					break
				}
				messageCount[connIndex]++
			}
		}(i)
	}

	// Start a test to generate WebSocket traffic
	time.Sleep(500 * time.Millisecond) // Let connections establish

	config := internal.TestConfig{
		Duration:          5 * time.Second,
		RequestsPerSecond: 50,
		RampUpSpeed:       10,
		RampUpInterval:    500 * time.Millisecond,
		MetricInterval:    200 * time.Millisecond, // Frequent updates
		TargetURL:         testServer.URL + "/api/test/ping",
	}

	configJSON, _ := json.Marshal(config)
	resp, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
	if err != nil {
		t.Fatalf("Failed to start WebSocket performance test: %v", err)
	}
	resp.Body.Close()

	// Wait for all connections to finish
	wg.Wait()

	// Validate that all connections received messages
	totalMessages := 0
	for i, count := range messageCount {
		if count == 0 {
			t.Errorf("WebSocket connection %d received no messages", i)
		}
		totalMessages += count
		t.Logf("WebSocket connection %d received %d messages", i, count)
	}

	if totalMessages == 0 {
		t.Error("No WebSocket messages received across all connections")
	}

	// Should have received multiple messages per connection
	avgMessagesPerConnection := totalMessages / numConnections
	if avgMessagesPerConnection < 5 {
		t.Errorf("Expected at least 5 messages per connection on average, got %d", avgMessagesPerConnection)
	}
}

// BenchmarkRequestGeneration benchmarks the request generation performance
func BenchmarkRequestGeneration(b *testing.B) {
	// Create test server
	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	config := internal.TestConfig{
		Duration:          1 * time.Second,
		RequestsPerSecond: 1000,
		RampUpSpeed:       200,
		RampUpInterval:    100 * time.Millisecond,
		MetricInterval:    500 * time.Millisecond,
		TargetURL:         testServer.URL + "/api/test/ping",
	}

	configJSON, _ := json.Marshal(config)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := http.Post(testServer.URL+"/api/test/start", "application/json", bytes.NewBuffer(configJSON))
		if err != nil {
			b.Fatalf("Failed to start benchmark test: %v", err)
		}
		resp.Body.Close()

		// Wait for test to complete
		time.Sleep(2 * time.Second)

		// Stop test if still running
		http.Post(testServer.URL+"/api/test/stop", "application/json", nil)
	}
}

// BenchmarkMetricsCollection benchmarks the metrics collection performance
func BenchmarkMetricsCollection(b *testing.B) {
	// This would benchmark the metrics collection system
	// For now, we'll create a simple benchmark that exercises the metrics API

	srv := server.NewServer()
	testServer := httptest.NewServer(srv.GetHandler())
	defer testServer.Close()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := http.Get(testServer.URL + "/api/test/status")
		if err != nil {
			b.Fatalf("Failed to get status: %v", err)
		}
		resp.Body.Close()
	}
}
