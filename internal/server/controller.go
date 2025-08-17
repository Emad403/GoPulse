package server

import (
	"fmt"
	"golang-load-tester/internal"
	"golang-load-tester/internal/errors"
	"golang-load-tester/internal/logging"
	"net/http"
	"sync"
	"time"
)

// Controller implements the TestController interface
type Controller struct {
	engine        internal.LoadTestEngine
	wsManager     internal.WebSocketManager
	mu            sync.RWMutex
	currentTest   *TestSession
	stopBroadcast chan struct{}
	logger        *logging.Logger
}

// TestSession holds information about the current test
type TestSession struct {
	ID        string
	Config    internal.TestConfig
	StartTime time.Time
	Results   *internal.TestResults
}

// NewController creates a new test controller
func NewController(engine internal.LoadTestEngine) *Controller {
	return &Controller{
		engine: engine,
		logger: logging.NewLogger("controller"),
	}
}

// NewControllerWithWebSocket creates a new test controller with WebSocket support
func NewControllerWithWebSocket(engine internal.LoadTestEngine, wsManager internal.WebSocketManager) *Controller {
	return &Controller{
		engine:    engine,
		wsManager: wsManager,
		logger:    logging.NewLogger("controller"),
	}
}

// StartTest starts a new load test with the given configuration
func (c *Controller) StartTest(config internal.TestConfig) *errors.AppError {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.logger.WithFields(map[string]interface{}{
		"operation": "start_test",
		"duration":  config.Duration,
		"rps":       config.RequestsPerSecond,
		"targetURL": config.TargetURL,
	}).Info("Starting load test")

	// Check if a test is already running
	if c.engine.IsRunning() {
		appErr := errors.TestRunningError("controller")
		c.logger.ErrorWithAppError(appErr)
		return appErr
	}

	// Validate configuration
	if appErr := c.validateConfig(config); appErr != nil {
		c.logger.ErrorWithAppError(appErr)
		return appErr
	}

	// Create new test session
	testID := fmt.Sprintf("test_%d", time.Now().Unix())
	c.currentTest = &TestSession{
		ID:        testID,
		Config:    config,
		StartTime: time.Now(),
	}

	// For now, we'll use a default request function
	// This will be replaced when the engine is fully implemented
	defaultRequestFunc := &DefaultRequestFunction{
		targetURL: config.TargetURL,
	}

	// Start the test
	if err := c.engine.StartTest(config, defaultRequestFunc); err != nil {
		c.currentTest = nil
		appErr := errors.InternalError("controller", "start_test", err)
		c.logger.ErrorWithAppError(appErr)
		return appErr
	}

	// Start broadcasting metrics if WebSocket manager is available
	if c.wsManager != nil {
		c.stopBroadcast = make(chan struct{})
		go c.startMetricsBroadcasting()
	}

	c.logger.WithField("testId", testID).Info("Load test started successfully")
	return nil
}

// StopTest stops the currently running test
func (c *Controller) StopTest() *errors.AppError {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.logger.Info("Stopping load test")

	if !c.engine.IsRunning() {
		appErr := errors.TestStoppedError("controller")
		c.logger.ErrorWithAppError(appErr)
		return appErr
	}

	if err := c.engine.StopTest(); err != nil {
		appErr := errors.InternalError("controller", "stop_test", err)
		c.logger.ErrorWithAppError(appErr)
		return appErr
	}

	// Stop metrics broadcasting
	if c.stopBroadcast != nil {
		close(c.stopBroadcast)
		c.stopBroadcast = nil
	}

	// Store final results
	if c.currentTest != nil {
		metrics := c.engine.GetMetrics()
		c.currentTest.Results = &internal.TestResults{
			TestID:         c.currentTest.ID,
			Config:         c.currentTest.Config,
			StartTime:      c.currentTest.StartTime,
			EndTime:        time.Now(),
			TotalRequests:  metrics.Overall.TotalRequests,
			SuccessfulReqs: int(float64(metrics.Overall.TotalRequests) * metrics.Overall.SuccessRate / 100),
			FailedRequests: metrics.Overall.TotalRequests - int(float64(metrics.Overall.TotalRequests)*metrics.Overall.SuccessRate/100),
			OverallMetrics: metrics.Overall,
			IntervalData:   []internal.MetricsData{}, // Will be populated by metrics collector
		}

		c.logger.WithFields(map[string]interface{}{
			"testId":        c.currentTest.ID,
			"totalRequests": metrics.Overall.TotalRequests,
			"successRate":   metrics.Overall.SuccessRate,
			"duration":      time.Since(c.currentTest.StartTime),
		}).Info("Load test completed")
	}

	// Broadcast final status
	if c.wsManager != nil {
		status := c.GetStatus()
		c.wsManager.BroadcastStatus(status)
	}

	return nil
}

// GetStatus returns the current test status
func (c *Controller) GetStatus() internal.TestStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.currentTest == nil || !c.engine.IsRunning() {
		return internal.TestStatus{
			IsRunning:   false,
			ElapsedTime: 0,
			Progress:    0,
		}
	}

	elapsed := time.Since(c.currentTest.StartTime)
	progress := float64(elapsed) / float64(c.currentTest.Config.Duration) * 100
	if progress > 100 {
		progress = 100
	}

	return internal.TestStatus{
		IsRunning:   true,
		StartTime:   c.currentTest.StartTime,
		ElapsedTime: elapsed,
		Progress:    progress,
	}
}

// GetResults returns the results of the last completed test
func (c *Controller) GetResults() internal.TestResults {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.currentTest == nil || c.currentTest.Results == nil {
		return internal.TestResults{}
	}

	return *c.currentTest.Results
}

// validateConfig validates the test configuration
func (c *Controller) validateConfig(config internal.TestConfig) *errors.AppError {
	if config.Duration <= 0 {
		return errors.ValidationError("controller", "duration", "Duration must be positive")
	}

	if config.RequestsPerSecond <= 0 {
		return errors.ValidationError("controller", "requestsPerSecond", "Requests per second must be positive")
	}

	if config.TargetURL == "" {
		return errors.ValidationError("controller", "targetURL", "Target URL is required")
	}

	if config.MetricInterval <= 0 {
		c.logger.Warn("Metric interval not specified, using default of 1 second")
		config.MetricInterval = time.Second // Default to 1 second
	}

	// Additional validation for ramp-up parameters
	if config.RampUpSpeed < 0 {
		return errors.ValidationError("controller", "rampUpSpeed", "Ramp-up speed cannot be negative")
	}

	if config.RampUpSpeed > 0 && config.RampUpInterval <= 0 {
		return errors.ValidationError("controller", "rampUpInterval", "Ramp-up interval must be positive when ramp-up speed is specified")
	}

	if config.RampUpSpeed > config.RequestsPerSecond {
		return errors.ValidationError("controller", "rampUpSpeed", "Ramp-up speed cannot exceed target requests per second")
	}

	return nil
}

// DefaultRequestFunction is a simple implementation for testing
type DefaultRequestFunction struct {
	targetURL string
}

func (d *DefaultRequestFunction) GenerateRequest() (*http.Request, error) {
	req, err := http.NewRequest("GET", d.targetURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "golang-load-tester/1.0")
	return req, nil
}

func (d *DefaultRequestFunction) GetMetadata() internal.FunctionMetadata {
	return internal.FunctionMetadata{
		Name:        "Default GET Request",
		Description: "Simple GET request to target URL",
		HTTPMethod:  "GET",
		ContentType: "application/json",
	}
}

// startMetricsBroadcasting starts broadcasting metrics at regular intervals
func (c *Controller) startMetricsBroadcasting() {
	if c.wsManager == nil {
		return
	}

	// Use the metric interval from the test config, or default to 1 second
	interval := time.Second
	if c.currentTest != nil && c.currentTest.Config.MetricInterval > 0 {
		interval = c.currentTest.Config.MetricInterval
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if !c.engine.IsRunning() {
				return
			}

			// Get current metrics
			metrics := c.engine.GetMetrics()

			// Broadcast interval metrics
			c.wsManager.BroadcastMetrics(metrics.Interval)

			// Broadcast current status
			status := c.GetStatus()
			c.wsManager.BroadcastStatus(status)

		case <-c.stopBroadcast:
			return
		}
	}
}
