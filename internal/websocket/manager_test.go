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

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func TestNewManager(t *testing.T) {
	manager := NewManager()

	if manager == nil {
		t.Fatal("NewManager() returned nil")
	}

	if manager.clients == nil {
		t.Error("Manager clients map is nil")
	}

	if manager.register == nil {
		t.Error("Manager register channel is nil")
	}

	if manager.unregister == nil {
		t.Error("Manager unregister channel is nil")
	}

	if manager.broadcast == nil {
		t.Error("Manager broadcast channel is nil")
	}

	if manager.running {
		t.Error("Manager should not be running initially")
	}
}

func TestManagerStartStop(t *testing.T) {
	manager := NewManager()

	// Test Start
	manager.Start()
	if !manager.running {
		t.Error("Manager should be running after Start()")
	}

	// Test multiple starts (should not panic)
	manager.Start()
	if !manager.running {
		t.Error("Manager should still be running after multiple Start() calls")
	}

	// Test Stop
	manager.Stop()
	if manager.running {
		t.Error("Manager should not be running after Stop()")
	}

	// Test multiple stops (should not panic)
	manager.Stop()
	if manager.running {
		t.Error("Manager should still not be running after multiple Stop() calls")
	}
}

func TestAddClient(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Create a test WebSocket server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatalf("Failed to upgrade connection: %v", err)
		}
		defer conn.Close()

		clientID := manager.AddClient(conn)
		if clientID == "" {
			t.Error("AddClient returned empty client ID")
		}

		// Wait a bit for registration to complete
		time.Sleep(100 * time.Millisecond)

		if manager.GetClientCount() != 1 {
			t.Errorf("Expected 1 client, got %d", manager.GetClientCount())
		}

		// Keep connection alive for a short time
		time.Sleep(200 * time.Millisecond)
	}))
	defer server.Close()

	// Connect to the test server
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer conn.Close()

	// Wait for connection to be processed
	time.Sleep(300 * time.Millisecond)
}

func TestRemoveClient(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Create a mock WebSocket connection
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatalf("Failed to upgrade connection: %v", err)
		}

		clientID := manager.AddClient(conn)
		if clientID == "" {
			t.Error("AddClient returned empty client ID")
		}

		// Wait for registration
		time.Sleep(100 * time.Millisecond)

		if manager.GetClientCount() != 1 {
			t.Errorf("Expected 1 client, got %d", manager.GetClientCount())
		}

		// Remove the client
		manager.RemoveClient(clientID)

		// Wait for unregistration
		time.Sleep(100 * time.Millisecond)

		if manager.GetClientCount() != 0 {
			t.Errorf("Expected 0 clients after removal, got %d", manager.GetClientCount())
		}

		conn.Close()
	}))
	defer server.Close()

	// Connect to the test server
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer conn.Close()

	// Wait for test to complete
	time.Sleep(300 * time.Millisecond)
}

func TestBroadcastMetrics(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Test that BroadcastMetrics doesn't panic and can handle the message
	testMetrics := internal.IntervalMetrics{
		RequestCount:    100,
		SuccessRate:     95.5,
		CurrentRPS:      50.0,
		AvgResponseTime: 150 * time.Millisecond,
		Timestamp:       time.Now(),
	}

	// This should not panic even with no clients
	manager.BroadcastMetrics(testMetrics)

	// Verify the message can be marshaled correctly
	message := Message{
		Type:      "metrics",
		Data:      testMetrics,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(message)
	if err != nil {
		t.Errorf("Failed to marshal metrics message: %v", err)
	}

	if len(data) == 0 {
		t.Error("Marshaled message should not be empty")
	}

	// Verify we can unmarshal it back
	var unmarshaled Message
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Errorf("Failed to unmarshal metrics message: %v", err)
	}

	if unmarshaled.Type != "metrics" {
		t.Errorf("Expected message type 'metrics', got '%s'", unmarshaled.Type)
	}
}

func TestBroadcastStatus(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Test that BroadcastStatus doesn't panic and can handle the message
	testStatus := internal.TestStatus{
		IsRunning:   true,
		StartTime:   time.Now(),
		ElapsedTime: 30 * time.Second,
		Progress:    0.5,
	}

	// This should not panic even with no clients
	manager.BroadcastStatus(testStatus)

	// Verify the message can be marshaled correctly
	message := Message{
		Type:      "status",
		Data:      testStatus,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(message)
	if err != nil {
		t.Errorf("Failed to marshal status message: %v", err)
	}

	if len(data) == 0 {
		t.Error("Marshaled message should not be empty")
	}

	// Verify we can unmarshal it back
	var unmarshaled Message
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Errorf("Failed to unmarshal status message: %v", err)
	}

	if unmarshaled.Type != "status" {
		t.Errorf("Expected message type 'status', got '%s'", unmarshaled.Type)
	}
}

func TestGetClientCount(t *testing.T) {
	manager := NewManager()
	manager.Start()
	defer manager.Stop()

	// Initially should have 0 clients
	if count := manager.GetClientCount(); count != 0 {
		t.Errorf("Expected 0 clients initially, got %d", count)
	}

	// Test with multiple connections would require more complex setup
	// This test verifies the basic functionality
}

func TestGenerateClientID(t *testing.T) {
	id1 := generateClientID()
	id2 := generateClientID()

	if id1 == "" {
		t.Error("generateClientID returned empty string")
	}

	if id2 == "" {
		t.Error("generateClientID returned empty string")
	}

	if id1 == id2 {
		t.Error("generateClientID should return unique IDs")
	}

	if !strings.HasPrefix(id1, "client_") {
		t.Error("Client ID should start with 'client_'")
	}
}

func TestClientClose(t *testing.T) {
	// Create a mock connection for testing
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Fatalf("Failed to upgrade connection: %v", err)
		}

		client := &Client{
			ID:        "test-client",
			Conn:      conn,
			Send:      make(chan []byte, 1),
			Connected: true,
		}

		// Test close
		client.close()

		if client.Connected {
			t.Error("Client should not be connected after close()")
		}

		// Test multiple closes (should not panic)
		client.close()
	}))
	defer server.Close()

	// Connect to the test server
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer conn.Close()

	// Wait for test to complete
	time.Sleep(100 * time.Millisecond)
}
