package server

import (
	"context"
	"fmt"
	"golang-load-tester/internal"
	"golang-load-tester/internal/errors"
	"golang-load-tester/internal/logging"
	"golang-load-tester/internal/websocket"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	gorillaws "github.com/gorilla/websocket"
)

// Server implements the WebServer interface using Gin
type Server struct {
	router     *gin.Engine
	httpServer *http.Server
	controller *Controller
	wsManager  internal.WebSocketManager
	port       int
	wsUpgrader gorillaws.Upgrader
	logger     *logging.Logger
}

// NewServer creates a new server instance
func NewServer() *Server {
	// Set Gin to release mode for production
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	// Add recovery middleware
	router.Use(gin.Recovery())

	// Add logging middleware
	router.Use(gin.Logger())

	// Create WebSocket manager
	wsManager := websocket.NewManager()

	return &Server{
		router:    router,
		wsManager: wsManager,
		logger:    logging.NewLogger("server"),
		wsUpgrader: gorillaws.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow connections from any origin in development
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
	}
}

// NewServerWithController creates a new server instance with a controller
func NewServerWithController(controller *Controller) *Server {
	server := NewServer()
	server.controller = controller
	return server
}

// NewServerWithEngine creates a new server instance with a load test engine
func NewServerWithEngine(engine internal.LoadTestEngine) *Server {
	server := NewServer()
	server.controller = NewControllerWithWebSocket(engine, server.wsManager)
	return server
}

// Start starts the HTTP server on the specified port
func (s *Server) Start(port int) error {
	s.port = port

	// Start WebSocket manager
	s.wsManager.Start()

	// Register all routes
	s.RegisterRoutes()

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Server failed to start: %v\n", err)
		}
	}()

	fmt.Printf("Server started on port %d\n", port)
	return nil
}

// Stop gracefully stops the HTTP server
func (s *Server) Stop() error {
	// Stop WebSocket manager first
	if s.wsManager != nil {
		s.wsManager.Stop()
	}

	if s.httpServer == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.httpServer.Shutdown(ctx)
}

// RegisterRoutes sets up all the routes and middleware
func (s *Server) RegisterRoutes() {
	// Add CORS middleware
	s.router.Use(corsMiddleware())

	// Add error handling middleware
	s.router.Use(s.errorHandlingMiddleware())

	// Serve static files from web directory
	s.router.Static("/static", "./web/static")
	s.router.StaticFile("/", "./web/templates/index.html")
	s.router.StaticFile("/index.html", "./web/templates/index.html")

	// API routes group
	api := s.router.Group("/api")
	{
		// Health check endpoint
		api.GET("/health", s.healthCheck)

		// Test control endpoints
		test := api.Group("/test")
		{
			test.POST("/start", s.startTest)
			test.POST("/stop", s.stopTest)
			test.GET("/status", s.getTestStatus)
			test.GET("/results", s.getTestResults)
		}

		// File upload endpoints
		upload := api.Group("/upload")
		{
			upload.POST("/function", s.uploadFunction)
		}
	}

	// WebSocket endpoint
	s.router.GET("/ws", s.handleWebSocket)
}

// healthCheck handles the health check endpoint
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "golang-load-tester",
	})
}

// corsMiddleware adds CORS headers for frontend communication
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// errorHandlingMiddleware provides centralized error handling
func (s *Server) errorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				appErr := errors.InternalError("server", "panic_recovery",
					&errors.PanicError{Value: r})

				s.logger.ErrorWithAppError(appErr)
				errors.WriteErrorResponseWithTraceID(c.Writer, appErr, getTraceID(c))
				c.Abort()
			}
		}()

		c.Next()

		// Handle any errors that were set during request processing
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			if appErr, ok := err.Err.(*errors.AppError); ok {
				s.logger.ErrorWithAppError(appErr)
				errors.WriteErrorResponseWithTraceID(c.Writer, appErr, getTraceID(c))
			} else {
				// Convert generic error to AppError
				appErr := errors.InternalError("server", "request_processing", err.Err)
				s.logger.ErrorWithAppError(appErr)
				errors.WriteErrorResponseWithTraceID(c.Writer, appErr, getTraceID(c))
			}
			c.Abort()
		}
	}
}

// getTraceID extracts trace ID from Gin context
func getTraceID(c *gin.Context) string {
	if traceID := c.GetHeader("X-Trace-ID"); traceID != "" {
		return traceID
	}
	if traceID, exists := c.Get("traceId"); exists {
		if id, ok := traceID.(string); ok {
			return id
		}
	}
	return ""
}

// startTest handles POST /api/test/start
func (s *Server) startTest(c *gin.Context) {
	if s.controller == nil {
		appErr := errors.InternalError("server", "start_test",
			fmt.Errorf("test controller not initialized"))
		c.Error(appErr)
		return
	}

	var config internal.TestConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		appErr := errors.ValidationError("server", "request_body",
			"Invalid request body format")
		appErr.Details = err.Error()
		c.Error(appErr)
		return
	}

	s.logger.WithFields(map[string]interface{}{
		"operation": "start_test",
		"config":    config,
	}).Info("Received start test request")

	if appErr := s.controller.StartTest(config); appErr != nil {
		c.Error(appErr)
		return
	}

	s.logger.Info("Test started successfully via API")
	c.JSON(http.StatusOK, gin.H{
		"message": "Test started successfully",
		"status":  "running",
	})
}

// stopTest handles POST /api/test/stop
func (s *Server) stopTest(c *gin.Context) {
	if s.controller == nil {
		appErr := errors.InternalError("server", "stop_test",
			fmt.Errorf("test controller not initialized"))
		c.Error(appErr)
		return
	}

	s.logger.Info("Received stop test request")

	if appErr := s.controller.StopTest(); appErr != nil {
		c.Error(appErr)
		return
	}

	s.logger.Info("Test stopped successfully via API")
	c.JSON(http.StatusOK, gin.H{
		"message": "Test stopped successfully",
		"status":  "stopped",
	})
}

// getTestStatus handles GET /api/test/status
func (s *Server) getTestStatus(c *gin.Context) {
	if s.controller == nil {
		appErr := errors.InternalError("server", "get_test_status",
			fmt.Errorf("test controller not initialized"))
		c.Error(appErr)
		return
	}

	status := s.controller.GetStatus()
	c.JSON(http.StatusOK, status)
}

// getTestResults handles GET /api/test/results
func (s *Server) getTestResults(c *gin.Context) {
	if s.controller == nil {
		appErr := errors.InternalError("server", "get_test_results",
			fmt.Errorf("test controller not initialized"))
		c.Error(appErr)
		return
	}

	results := s.controller.GetResults()
	c.JSON(http.StatusOK, results)
}

// uploadFunction handles POST /api/upload/function
func (s *Server) uploadFunction(c *gin.Context) {
	// Set maximum file size (10MB)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 10<<20)

	s.logger.Info("Received function upload request")

	file, header, err := c.Request.FormFile("function")
	if err != nil {
		appErr := errors.ValidationError("server", "file_upload",
			"Failed to get uploaded file")
		appErr.Details = err.Error()
		c.Error(appErr)
		return
	}
	defer file.Close()

	s.logger.WithFields(map[string]interface{}{
		"filename": header.Filename,
		"size":     header.Size,
	}).Info("Processing uploaded function file")

	// Validate file extension
	if !isValidGoFile(header.Filename) {
		appErr := errors.ValidationError("server", "file_extension",
			"Invalid file type")
		appErr.Details = "Only .go files are allowed"
		c.Error(appErr)
		return
	}

	// Validate file size
	if header.Size > 10<<20 { // 10MB
		appErr := errors.ValidationError("server", "file_size",
			"File too large")
		appErr.Details = "Maximum file size is 10MB"
		c.Error(appErr)
		return
	}

	// Read file content
	content := make([]byte, header.Size)
	_, err = file.Read(content)
	if err != nil {
		appErr := errors.InternalError("server", "file_read", err)
		c.Error(appErr)
		return
	}

	// Validate Go code syntax
	if err := validateGoCode(string(content)); err != nil {
		appErr := errors.CompilationError("server",
			"Go code validation failed", err)
		c.Error(appErr)
		return
	}

	// Store the function temporarily
	functionID, err := s.storeTempFunction(header.Filename, content)
	if err != nil {
		appErr := errors.InternalError("server", "store_function", err)
		c.Error(appErr)
		return
	}

	s.logger.WithField("functionId", functionID).Info("Function uploaded and stored successfully")

	c.JSON(http.StatusOK, gin.H{
		"message":    "Function uploaded successfully",
		"functionId": functionID,
		"filename":   header.Filename,
		"size":       header.Size,
	})
}

// isValidGoFile checks if the filename has a .go extension
func isValidGoFile(filename string) bool {
	return len(filename) > 3 && filename[len(filename)-3:] == ".go"
}

// validateGoCode performs basic validation of Go code
func validateGoCode(code string) error {
	// Basic validation - check for required function signature
	// This is a simplified validation, real implementation would use go/parser

	if len(code) == 0 {
		return fmt.Errorf("empty file")
	}

	// Check for package declaration
	if !strings.Contains(code, "package ") {
		return fmt.Errorf("missing package declaration")
	}

	// Check for GenerateRequest function
	if !strings.Contains(code, "GenerateRequest()") {
		return fmt.Errorf("missing GenerateRequest() function")
	}

	// Check for GetMetadata function
	if !strings.Contains(code, "GetMetadata()") {
		return fmt.Errorf("missing GetMetadata() function")
	}

	return nil
}

// storeTempFunction stores the uploaded function in a temporary location
func (s *Server) storeTempFunction(filename string, content []byte) (string, error) {
	// Generate unique function ID
	functionID := fmt.Sprintf("func_%d_%s", time.Now().Unix(), filename)

	// Create temp directory if it doesn't exist
	tempDir := "./temp/functions"
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	// Write file to temp location
	filepath := fmt.Sprintf("%s/%s", tempDir, functionID)
	if err := os.WriteFile(filepath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write temp file: %w", err)
	}

	return functionID, nil
}

// handleWebSocket handles WebSocket upgrade requests
func (s *Server) handleWebSocket(c *gin.Context) {
	conn, err := s.wsUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		fmt.Printf("Failed to upgrade WebSocket connection: %v\n", err)
		return
	}

	clientID := s.wsManager.AddClient(conn)
	if clientID == "" {
		fmt.Printf("Failed to add WebSocket client\n")
		conn.Close()
		return
	}

	fmt.Printf("WebSocket client %s connected\n", clientID)
}

// GetWebSocketManager returns the WebSocket manager instance
func (s *Server) GetWebSocketManager() internal.WebSocketManager {
	return s.wsManager
}
