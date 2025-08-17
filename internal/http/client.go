package http

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"golang-load-tester/internal/errors"
	"golang-load-tester/internal/logging"
)

// ClientConfig holds HTTP client configuration
type ClientConfig struct {
	Timeout         time.Duration
	ConnectTimeout  time.Duration
	KeepAlive       time.Duration
	MaxIdleConns    int
	MaxConnsPerHost int
	RetryAttempts   int
	RetryDelay      time.Duration
	InsecureSkipTLS bool
}

// DefaultClientConfig returns a default HTTP client configuration
func DefaultClientConfig() *ClientConfig {
	return &ClientConfig{
		Timeout:         30 * time.Second,
		ConnectTimeout:  10 * time.Second,
		KeepAlive:       30 * time.Second,
		MaxIdleConns:    100,
		MaxConnsPerHost: 10,
		RetryAttempts:   3,
		RetryDelay:      1 * time.Second,
		InsecureSkipTLS: false,
	}
}

// LoadTestClient wraps http.Client with retry logic and error handling
type LoadTestClient struct {
	client *http.Client
	config *ClientConfig
	logger *logging.Logger
}

// NewLoadTestClient creates a new HTTP client with the specified configuration
func NewLoadTestClient(config *ClientConfig) *LoadTestClient {
	if config == nil {
		config = DefaultClientConfig()
	}

	// Create custom transport with timeouts
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   config.ConnectTimeout,
			KeepAlive: config.KeepAlive,
		}).DialContext,
		MaxIdleConns:          config.MaxIdleConns,
		MaxIdleConnsPerHost:   config.MaxConnsPerHost,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	// Configure TLS if needed
	if config.InsecureSkipTLS {
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   config.Timeout,
	}

	return &LoadTestClient{
		client: client,
		config: config,
		logger: logging.NewLogger("http_client"),
	}
}

// Do executes an HTTP request with retry logic and comprehensive error handling
func (c *LoadTestClient) Do(req *http.Request) (*http.Response, *errors.AppError) {
	return c.DoWithContext(context.Background(), req)
}

// DoWithContext executes an HTTP request with context, retry logic and error handling
func (c *LoadTestClient) DoWithContext(ctx context.Context, req *http.Request) (*http.Response, *errors.AppError) {
	var lastErr error
	var resp *http.Response

	for attempt := 0; attempt <= c.config.RetryAttempts; attempt++ {
		// Clone the request for each attempt
		reqClone := c.cloneRequest(req, ctx)

		startTime := time.Now()
		resp, lastErr = c.client.Do(reqClone)
		duration := time.Since(startTime)

		// Log the attempt
		c.logger.WithFields(map[string]interface{}{
			"url":      req.URL.String(),
			"method":   req.Method,
			"attempt":  attempt + 1,
			"duration": duration,
		}).Debug("HTTP request attempt")

		if lastErr == nil {
			// Request succeeded
			if c.isRetryableStatusCode(resp.StatusCode) && attempt < c.config.RetryAttempts {
				// Server error that might be transient, retry
				resp.Body.Close()
				c.logger.WithFields(map[string]interface{}{
					"statusCode": resp.StatusCode,
					"attempt":    attempt + 1,
				}).Warn("Retrying request due to server error")

				c.waitForRetry(ctx, attempt)
				continue
			}

			// Success or non-retryable error
			return resp, nil
		}

		// Categorize the error
		appErr := c.categorizeError(lastErr, req, duration)

		// Check if error is retryable
		if !appErr.IsRecoverable() || attempt >= c.config.RetryAttempts {
			c.logger.WithError(appErr).WithFields(map[string]interface{}{
				"url":     req.URL.String(),
				"attempt": attempt + 1,
			}).Error("HTTP request failed permanently")
			return nil, appErr
		}

		// Log retry attempt
		c.logger.WithError(appErr).WithFields(map[string]interface{}{
			"url":     req.URL.String(),
			"attempt": attempt + 1,
		}).Warn("HTTP request failed, retrying")

		// Wait before retry
		c.waitForRetry(ctx, attempt)
	}

	// All retries exhausted
	appErr := c.categorizeError(lastErr, req, 0)
	appErr.Details = fmt.Sprintf("All %d retry attempts exhausted", c.config.RetryAttempts+1)

	return nil, appErr
}

// cloneRequest creates a copy of the HTTP request with the given context
func (c *LoadTestClient) cloneRequest(req *http.Request, ctx context.Context) *http.Request {
	reqClone := req.Clone(ctx)

	// Ensure we have a fresh body for each attempt if it's a reader
	if req.Body != nil && req.GetBody != nil {
		body, err := req.GetBody()
		if err == nil {
			reqClone.Body = body
		}
	}

	return reqClone
}

// categorizeError categorizes network errors into appropriate AppError types
func (c *LoadTestClient) categorizeError(err error, req *http.Request, duration time.Duration) *errors.AppError {
	if err == nil {
		return nil
	}

	errStr := err.Error()

	// Timeout errors
	if isTimeoutError(err) {
		appErr := errors.TimeoutError("http_client", "request", c.config.Timeout)
		appErr.Details = fmt.Sprintf("Request to %s timed out after %v", req.URL.String(), duration)
		return appErr
	}

	// Connection errors
	if isConnectionError(err) {
		appErr := errors.NetworkError("http_client", "connection", err)
		appErr.Details = fmt.Sprintf("Failed to connect to %s", req.URL.Host)
		appErr.Recoverable = true
		return appErr
	}

	// DNS errors
	if isDNSError(err) {
		appErr := errors.NetworkError("http_client", "dns_resolution", err)
		appErr.Details = fmt.Sprintf("DNS resolution failed for %s", req.URL.Host)
		appErr.Recoverable = false // DNS errors are usually not transient
		return appErr
	}

	// TLS errors
	if isTLSError(err) {
		appErr := errors.NetworkError("http_client", "tls_handshake", err)
		appErr.Details = fmt.Sprintf("TLS handshake failed for %s", req.URL.Host)
		appErr.Recoverable = false // TLS errors are usually configuration issues
		return appErr
	}

	// Context cancellation
	if isContextError(err) {
		return errors.NewError(errors.ErrorTypeExecution, "http_client", "CONTEXT_CANCELLED",
			"Request was cancelled").
			WithCause(err).
			WithSeverity(errors.SeverityMedium).
			WithRecoverable(false).
			Build()
	}

	// Generic network error
	appErr := errors.NetworkError("http_client", "request", err)
	appErr.Details = fmt.Sprintf("Network error for %s: %s", req.URL.String(), errStr)
	appErr.Recoverable = true
	return appErr
}

// isRetryableStatusCode checks if an HTTP status code indicates a retryable error
func (c *LoadTestClient) isRetryableStatusCode(statusCode int) bool {
	switch statusCode {
	case http.StatusInternalServerError, // 500
		http.StatusBadGateway,                    // 502
		http.StatusServiceUnavailable,            // 503
		http.StatusGatewayTimeout,                // 504
		http.StatusInsufficientStorage,           // 507
		http.StatusNetworkAuthenticationRequired: // 511
		return true
	default:
		return false
	}
}

// waitForRetry implements exponential backoff with jitter
func (c *LoadTestClient) waitForRetry(ctx context.Context, attempt int) {
	if attempt == 0 {
		return // No delay for first retry
	}

	// Exponential backoff: base_delay * 2^attempt
	delay := c.config.RetryDelay * time.Duration(1<<uint(attempt-1))

	// Cap the delay at 30 seconds
	if delay > 30*time.Second {
		delay = 30 * time.Second
	}

	c.logger.WithFields(map[string]interface{}{
		"attempt": attempt + 1,
		"delay":   delay,
	}).Debug("Waiting before retry")

	select {
	case <-ctx.Done():
		return
	case <-time.After(delay):
		return
	}
}

// Error classification helper functions

func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}

	// Check for context deadline exceeded
	if err == context.DeadlineExceeded {
		return true
	}

	// Check for net.Error timeout
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}

	// Check error message for timeout indicators
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "deadline exceeded")
}

func isConnectionError(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "connection refused") ||
		strings.Contains(errStr, "connection reset") ||
		strings.Contains(errStr, "broken pipe") ||
		strings.Contains(errStr, "no route to host") ||
		strings.Contains(errStr, "network is unreachable")
}

func isDNSError(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "no such host") ||
		strings.Contains(errStr, "dns") ||
		strings.Contains(errStr, "name resolution")
}

func isTLSError(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "tls") ||
		strings.Contains(errStr, "certificate") ||
		strings.Contains(errStr, "handshake")
}

func isContextError(err error) bool {
	return err == context.Canceled || err == context.DeadlineExceeded
}

// GetStats returns client statistics
func (c *LoadTestClient) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"timeout":         c.config.Timeout,
		"connectTimeout":  c.config.ConnectTimeout,
		"retryAttempts":   c.config.RetryAttempts,
		"retryDelay":      c.config.RetryDelay,
		"maxIdleConns":    c.config.MaxIdleConns,
		"maxConnsPerHost": c.config.MaxConnsPerHost,
	}
}
