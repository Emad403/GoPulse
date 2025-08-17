package server

import (
	"golang-load-tester/internal"
	"golang-load-tester/internal/errors"

	"github.com/gorilla/websocket"
)

// WebServer defines the interface for the HTTP server
type WebServer interface {
	Start(port int) error
	Stop() error
	RegisterRoutes()
}

// TestController defines the interface for handling test-related API requests
type TestController interface {
	StartTest(config internal.TestConfig) *errors.AppError
	StopTest() *errors.AppError
	GetStatus() internal.TestStatus
	GetResults() internal.TestResults
}

// WebSocketManager defines the interface for managing WebSocket connections
type WebSocketManager interface {
	AddClient(conn *websocket.Conn) string
	RemoveClient(clientID string)
	BroadcastMetrics(metrics internal.IntervalMetrics)
	BroadcastStatus(status internal.TestStatus)
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}
