package websocket

import (
	"encoding/json"
	"fmt"
	"golang-load-tester/internal"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Client represents a WebSocket client connection
type Client struct {
	ID        string
	Conn      *websocket.Conn
	Send      chan []byte
	LastPing  time.Time
	Connected bool
	mu        sync.RWMutex
}

// Manager manages WebSocket connections and broadcasting
type Manager struct {
	clients    map[string]*Client
	register   chan *Client
	unregister chan *Client
	broadcast  chan []byte
	mu         sync.RWMutex
	running    bool
	done       chan struct{}
}

// Message represents a WebSocket message
type Message struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

// NewManager creates a new WebSocket manager
func NewManager() *Manager {
	return &Manager{
		clients:    make(map[string]*Client),
		register:   make(chan *Client, 10),
		unregister: make(chan *Client, 10),
		broadcast:  make(chan []byte, 100),
		done:       make(chan struct{}),
	}
}

// Start begins the WebSocket manager's main loop
func (m *Manager) Start() {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.mu.Unlock()

	go m.run()
}

// Stop gracefully stops the WebSocket manager
func (m *Manager) Stop() {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return
	}
	m.running = false
	m.mu.Unlock()

	close(m.done)

	// Close all client connections
	m.mu.RLock()
	for _, client := range m.clients {
		client.close()
	}
	m.mu.RUnlock()
}

// AddClient adds a new WebSocket client connection
func (m *Manager) AddClient(conn *websocket.Conn) string {
	clientID := generateClientID()

	client := &Client{
		ID:        clientID,
		Conn:      conn,
		Send:      make(chan []byte, 256),
		LastPing:  time.Now(),
		Connected: true,
	}

	// Set up connection handlers
	conn.SetCloseHandler(func(code int, text string) error {
		log.Printf("WebSocket client %s disconnected: %d %s", clientID, code, text)
		m.RemoveClient(clientID)
		return nil
	})

	conn.SetPongHandler(func(string) error {
		client.mu.Lock()
		client.LastPing = time.Now()
		client.mu.Unlock()
		return nil
	})

	// Start client goroutines
	go client.writePump()
	go client.readPump(m)

	// Register the client
	select {
	case m.register <- client:
		log.Printf("WebSocket client %s registered", clientID)
	default:
		log.Printf("Failed to register WebSocket client %s: channel full", clientID)
		client.close()
		return ""
	}

	return clientID
}

// RemoveClient removes a WebSocket client connection
func (m *Manager) RemoveClient(clientID string) {
	m.mu.RLock()
	client, exists := m.clients[clientID]
	m.mu.RUnlock()

	if exists {
		select {
		case m.unregister <- client:
			log.Printf("WebSocket client %s unregistered", clientID)
		default:
			log.Printf("Failed to unregister WebSocket client %s: channel full", clientID)
		}
	}
}

// BroadcastMetrics broadcasts metrics to all connected clients
func (m *Manager) BroadcastMetrics(metrics internal.IntervalMetrics) {
	message := Message{
		Type:      "metrics",
		Data:      metrics,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal metrics message: %v", err)
		return
	}

	select {
	case m.broadcast <- data:
	default:
		log.Printf("Failed to broadcast metrics: channel full")
	}
}

// BroadcastStatus broadcasts test status to all connected clients
func (m *Manager) BroadcastStatus(status internal.TestStatus) {
	message := Message{
		Type:      "status",
		Data:      status,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal status message: %v", err)
		return
	}

	select {
	case m.broadcast <- data:
	default:
		log.Printf("Failed to broadcast status: channel full")
	}
}

// GetClientCount returns the number of connected clients
func (m *Manager) GetClientCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.clients)
}

// run is the main loop for the WebSocket manager
func (m *Manager) run() {
	ticker := time.NewTicker(30 * time.Second) // Ping clients every 30 seconds
	defer ticker.Stop()

	for {
		select {
		case client := <-m.register:
			m.mu.Lock()
			m.clients[client.ID] = client
			m.mu.Unlock()
			log.Printf("Client %s connected. Total clients: %d", client.ID, len(m.clients))

		case client := <-m.unregister:
			m.mu.Lock()
			if _, ok := m.clients[client.ID]; ok {
				delete(m.clients, client.ID)
				client.close()
			}
			m.mu.Unlock()
			log.Printf("Client %s disconnected. Total clients: %d", client.ID, len(m.clients))

		case message := <-m.broadcast:
			m.mu.RLock()
			for clientID, client := range m.clients {
				select {
				case client.Send <- message:
				default:
					// Client's send channel is full, remove the client
					log.Printf("Client %s send channel full, removing", clientID)
					delete(m.clients, clientID)
					client.close()
				}
			}
			m.mu.RUnlock()

		case <-ticker.C:
			// Send ping to all clients to keep connections alive
			m.pingClients()

		case <-m.done:
			return
		}
	}
}

// pingClients sends ping messages to all connected clients
func (m *Manager) pingClients() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for clientID, client := range m.clients {
		client.mu.RLock()
		lastPing := client.LastPing
		client.mu.RUnlock()

		// Remove clients that haven't responded to ping in 60 seconds
		if time.Since(lastPing) > 60*time.Second {
			log.Printf("Client %s ping timeout, removing", clientID)
			select {
			case m.unregister <- client:
			default:
			}
			continue
		}

		// Send ping
		select {
		case client.Send <- []byte(`{"type":"ping","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`):
		default:
			// Client send channel is full
			log.Printf("Client %s send channel full during ping, removing", clientID)
			select {
			case m.unregister <- client:
			default:
			}
		}
	}
}

// close closes the client connection and channels
func (c *Client) close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.Connected {
		return
	}

	c.Connected = false
	c.Conn.Close()
	close(c.Send)
}

// writePump handles writing messages to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("WebSocket write error for client %s: %v", c.ID, err)
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("WebSocket ping error for client %s: %v", c.ID, err)
				return
			}
		}
	}
}

// readPump handles reading messages from the WebSocket connection
func (c *Client) readPump(manager *Manager) {
	defer func() {
		manager.RemoveClient(c.ID)
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))

	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error for client %s: %v", c.ID, err)
			}
			break
		}

		// Update read deadline
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	}
}

// generateClientID generates a unique client ID
func generateClientID() string {
	return fmt.Sprintf("client_%d_%d", time.Now().UnixNano(), time.Now().Unix()%1000)
}
