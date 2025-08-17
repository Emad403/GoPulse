package websocket

import (
	"encoding/json"
	"golang-load-tester/internal"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// MockLoadTestEngine is a mock implementation for testing
type MockLoadTestEngine struct {
	running bool
	metrics internal.Metrics
}

func (m *MockLoadTestEngine) StartTest(config internal.TestConfig, requestFunc internal.RequestFunction) error {
	m.running = true
	return nil
}

func (m *MockLoadTestEngine) StopTest() error {
	m.running = false
	return nil
}

func (m *MockLoadTestEngine) GetMetrics() internal.Metrics {
	return m.metrics
}

func (m *MockLoadTestEngine) IsRunning() bool {
	return m.running
}

func (m *MockLoadTestEngine) SetMetrics(metrics internal.Metrics) {
	m.metrics = metrics
}

func TestWebSocketIntegration(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Create a test server that handles WebSocket connections
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatalf("Failed to upgrade connection: %v", err)
		}
		defer conn.Close()

		// Add client to manager
		clientID := manager.AddClient(conn)
		if clientID == "" {
			t.Error("Failed to add client")
			return
		}

		// Wait for client registration
		time.Sleep(100 * time.Millisecond)

		// Send test metrics
		testMetrics := internal.IntervalMetrics{
			RequestCount:    50,
			SuccessRate:     98.0,
			CurrentRPS:      25.5,
			AvgResponseTime: 120 * time.Millisecond,
			Timestamp:       time.Now(),
		}

		manager.BroadcastMetrics(testMetrics)

		// Send test status
		testStatus := internal.TestStatus{
			IsRunning:   true,
			StartTime:   time.Now().Add(-30 * time.Second),
			ElapsedTime: 30 * time.Second,
			Progress:    0.3,
		}

		manager.BroadcastStatus(testStatus)

		// Keep connection alive for message processing
		time.Sleep(500 * time.Millisecond)
	}))
	defer server.Close()

	// Connect to the test server
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer conn.Close()

	// Track received messages
	metricsReceived := false
	statusReceived := false

	// Set read deadline
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	// Read messages
	for i := 0; i < 10; i++ { // Limit iterations to prevent infinite loop
		_, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "metrics":
			metricsReceived = true
		case "status":
			statusReceived = true
		case "ping":
			// Ignore ping messages
			continue
		}

		// Break if we received both message types
		if metricsReceived && statusReceived {
			break
		}
	}

	if !metricsReceived {
		t.Error("Did not receive metrics message")
	}

	if !statusReceived {
		t.Error("Did not receive status message")
	}
}

func TestWebSocketRateLimiting(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Test that broadcast doesn't block when channel is full
	testMetrics := internal.IntervalMetrics{
		RequestCount:    100,
		SuccessRate:     95.0,
		CurrentRPS:      50.0,
		AvgResponseTime: 100 * time.Millisecond,
		Timestamp:       time.Now(),
	}

	// Send many broadcasts rapidly
	for i := 0; i < 200; i++ {
		manager.BroadcastMetrics(testMetrics)
	}

	// Should not panic or block indefinitely
	time.Sleep(100 * time.Millisecond)
}

func TestWebSocketClientDisconnection(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrader := websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatalf("Failed to upgrade connection: %v", err)
		}

		// Add client and immediately close
		clientID := manager.AddClient(conn)
		if clientID == "" {
			t.Error("Failed to add client")
			return
		}

		// Wait for registration
		time.Sleep(100 * time.Millisecond)

		// Verify client is registered
		if manager.GetClientCount() != 1 {
			t.Errorf("Expected 1 client, got %d", manager.GetClientCount())
		}

		// Close connection
		conn.Close()

		// Wait for cleanup
		time.Sleep(200 * time.Millisecond)

		// Verify client is removed
		if manager.GetClientCount() != 0 {
			t.Errorf("Expected 0 clients after disconnect, got %d", manager.GetClientCount())
		}
	}))
	defer server.Close()

	// Connect to the test server
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer conn.Close()

	// Connection will be closed by the server handler
	// Wait for test to complete
	time.Sleep(500 * time.Millisecond)
}

func TestWebSocketMessageQueuing(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Test that multiple broadcasts work without blocking
	testMetrics := internal.IntervalMetrics{
		RequestCount:    100,
		SuccessRate:     95.0,
		CurrentRPS:      50.0,
		AvgResponseTime: 100 * time.Millisecond,
		Timestamp:       time.Now(),
	}

	// Send multiple messages rapidly - should not block or panic
	for i := 0; i < 5; i++ {
		manager.BroadcastMetrics(testMetrics)
		manager.BroadcastStatus(internal.TestStatus{
			IsRunning:   true,
			StartTime:   time.Now(),
			ElapsedTime: time.Duration(i) * time.Second,
			Progress:    float64(i) * 0.2,
		})
	}

	// Should complete without issues
	time.Sleep(100 * time.Millisecond)
}
