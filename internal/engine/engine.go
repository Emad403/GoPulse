package engine

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang-load-tester/internal"
	"golang-load-tester/internal/errors"
	httpclient "golang-load-tester/internal/http"
	"golang-load-tester/internal/logging"
)

// LoadTestEngine implements the LoadTestEngine interface
type LoadTestEngine struct {
	mu               sync.RWMutex
	isRunning        bool
	ctx              context.Context
	cancel           context.CancelFunc
	config           internal.TestConfig
	requestFunc      internal.RequestFunction
	metricsCollector internal.MetricsCollector
	httpClient       *httpclient.LoadTestClient
	startTime        time.Time
	endTime          time.Time
	logger           *logging.Logger

	// Metrics reporting
	metricsReportChan chan internal.IntervalMetrics
	stopMetricsChan   chan struct{}
}

// NewLoadTestEngine creates a new LoadTestEngine instance
func NewLoadTestEngine(metricsCollector internal.MetricsCollector) *LoadTestEngine {
	// Create HTTP client with default configuration
	clientConfig := httpclient.DefaultClientConfig()
	httpClient := httpclient.NewLoadTestClient(clientConfig)

	return &LoadTestEngine{
		metricsCollector:  metricsCollector,
		metricsReportChan: make(chan internal.IntervalMetrics, 100),
		stopMetricsChan:   make(chan struct{}),
		logger:            logging.NewLogger("engine"),
		httpClient:        httpClient,
	}
}

// NewLoadTestEngineWithHTTPConfig creates a new LoadTestEngine with custom HTTP configuration
func NewLoadTestEngineWithHTTPConfig(metricsCollector internal.MetricsCollector, httpConfig *httpclient.ClientConfig) *LoadTestEngine {
	httpClient := httpclient.NewLoadTestClient(httpConfig)

	return &LoadTestEngine{
		metricsCollector:  metricsCollector,
		metricsReportChan: make(chan internal.IntervalMetrics, 100),
		stopMetricsChan:   make(chan struct{}),
		logger:            logging.NewLogger("engine"),
		httpClient:        httpClient,
	}
}

// StartTest starts a load test with the given configuration and request function
func (e *LoadTestEngine) StartTest(config internal.TestConfig, requestFunc internal.RequestFunction) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.isRunning {
		return fmt.Errorf("test is already running")
	}

	// Validate configuration
	if err := e.validateConfig(config); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	// Reset metrics collector
	e.metricsCollector.Reset()

	// Set up test context
	e.ctx, e.cancel = context.WithTimeout(context.Background(), config.Duration)
	e.config = config
	e.requestFunc = requestFunc
	e.isRunning = true
	e.startTime = time.Now()

	// Start metrics reporting goroutine
	go e.reportMetrics()

	// Start the test execution in a goroutine
	go e.executeTest()

	return nil
}

// StopTest stops the currently running test
func (e *LoadTestEngine) StopTest() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.isRunning {
		return fmt.Errorf("no test is currently running")
	}

	if e.cancel != nil {
		e.cancel()
	}

	// Stop metrics reporting
	select {
	case e.stopMetricsChan <- struct{}{}:
	default:
	}

	return nil
}

// IsRunning returns whether a test is currently running
func (e *LoadTestEngine) IsRunning() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.isRunning
}

// GetMetrics returns the current metrics
func (e *LoadTestEngine) GetMetrics() internal.Metrics {
	return internal.Metrics{
		Interval: e.metricsCollector.GetIntervalMetrics(),
		Overall:  e.metricsCollector.GetOverallMetrics(),
	}
}

// validateConfig validates the test configuration
func (e *LoadTestEngine) validateConfig(config internal.TestConfig) error {
	if config.Duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}
	if config.RequestsPerSecond <= 0 {
		return fmt.Errorf("requests per second must be positive")
	}
	if config.TargetURL == "" {
		return fmt.Errorf("target URL cannot be empty")
	}
	if config.MetricInterval <= 0 {
		return fmt.Errorf("metric interval must be positive")
	}
	return nil
}

// executeTest runs the actual load test
func (e *LoadTestEngine) executeTest() {
	defer func() {
		e.mu.Lock()
		e.isRunning = false
		e.endTime = time.Now()
		e.mu.Unlock()

		// Stop metrics reporting
		select {
		case e.stopMetricsChan <- struct{}{}:
		default:
		}
	}()

	// Check if ramp-up is configured
	if e.config.RampUpSpeed > 0 && e.config.RampUpInterval > 0 {
		e.executeTestWithRampUp()
	} else {
		e.executeTestConstantRate()
	}
}

// executeTestConstantRate runs the test at a constant rate
func (e *LoadTestEngine) executeTestConstantRate() {
	// Calculate interval between requests
	requestInterval := time.Second / time.Duration(e.config.RequestsPerSecond)
	ticker := time.NewTicker(requestInterval)
	defer ticker.Stop()

	// Make the first request immediately
	go e.executeRequest()

	// Start request generation loop
	for {
		select {
		case <-e.ctx.Done():
			// Test completed or stopped
			return
		case <-ticker.C:
			// Check if context is still valid before making request
			if e.ctx.Err() != nil {
				return
			}
			// Generate and execute request
			go e.executeRequest()
		}
	}
}

// executeTestWithRampUp runs the test with gradual RPS increase
func (e *LoadTestEngine) executeTestWithRampUp() {
	currentRPS := e.config.RampUpSpeed
	targetRPS := e.config.RequestsPerSecond
	rampUpInterval := e.config.RampUpInterval

	// Start with initial RPS
	requestInterval := time.Second / time.Duration(currentRPS)
	ticker := time.NewTicker(requestInterval)
	defer ticker.Stop()

	// Set up ramp-up ticker
	rampUpTicker := time.NewTicker(rampUpInterval)
	defer rampUpTicker.Stop()

	// Make the first request immediately
	go e.executeRequest()

	for {
		select {
		case <-e.ctx.Done():
			// Test completed or stopped
			return
		case <-ticker.C:
			// Generate and execute request
			go e.executeRequest()
		case <-rampUpTicker.C:
			// Increase RPS if we haven't reached target
			if currentRPS < targetRPS {
				// Calculate next RPS step
				nextRPS := e.calculateNextRPS(currentRPS, targetRPS)
				if nextRPS != currentRPS {
					currentRPS = nextRPS

					// Update ticker with new interval
					ticker.Stop()
					requestInterval = time.Second / time.Duration(currentRPS)
					ticker = time.NewTicker(requestInterval)
				}
			}
		}
	}
}

// calculateNextRPS calculates the next RPS value during ramp-up
func (e *LoadTestEngine) calculateNextRPS(currentRPS, targetRPS int) int {
	// Simple linear ramp-up: increase by ramp-up speed each interval
	nextRPS := currentRPS + e.config.RampUpSpeed
	if nextRPS > targetRPS {
		return targetRPS
	}
	return nextRPS
}

// executeRequest generates and executes a single HTTP request
func (e *LoadTestEngine) executeRequest() {
	startTime := time.Now()

	// Generate request using the provided function
	req, err := e.requestFunc.GenerateRequest()
	if err != nil {
		appErr := errors.NewError(errors.ErrorTypeExecution, "engine", "REQUEST_GENERATION_FAILED",
			"Failed to generate HTTP request").
			WithCause(err).
			WithSeverity(errors.SeverityMedium).
			WithRecoverable(true).
			Build()

		e.logger.WithError(appErr).Error("Request generation failed")
		e.metricsCollector.RecordRequest(0, 0, appErr)
		return
	}

	// Execute the HTTP request with retry logic and comprehensive error handling
	resp, appErr := e.httpClient.DoWithContext(e.ctx, req)
	duration := time.Since(startTime)

	if appErr != nil {
		e.logger.WithError(appErr).WithFields(map[string]interface{}{
			"url":      req.URL.String(),
			"method":   req.Method,
			"duration": duration,
		}).Error("HTTP request failed")

		e.metricsCollector.RecordRequest(duration, 0, appErr)
		return
	}
	defer resp.Body.Close()

	// Log successful requests at debug level
	e.logger.WithFields(map[string]interface{}{
		"url":        req.URL.String(),
		"method":     req.Method,
		"statusCode": resp.StatusCode,
		"duration":   duration,
	}).Debug("HTTP request completed")

	// Record the request metrics
	e.metricsCollector.RecordRequest(duration, resp.StatusCode, nil)
}

// reportMetrics handles interval-based metrics reporting
func (e *LoadTestEngine) reportMetrics() {
	ticker := time.NewTicker(e.config.MetricInterval)
	defer ticker.Stop()

	for {
		select {
		case <-e.ctx.Done():
			// Test completed
			return
		case <-e.stopMetricsChan:
			// Explicitly stopped
			return
		case <-ticker.C:
			// Report interval metrics
			metrics := e.metricsCollector.GetIntervalMetrics()

			// Send metrics to channel (non-blocking)
			select {
			case e.metricsReportChan <- metrics:
			default:
				// Channel is full, skip this report
			}

			// Reset interval metrics for next period
			e.metricsCollector.Reset()
		}
	}
}

// GetMetricsChannel returns the channel for receiving interval metrics
func (e *LoadTestEngine) GetMetricsChannel() <-chan internal.IntervalMetrics {
	return e.metricsReportChan
}
