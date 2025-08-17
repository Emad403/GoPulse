package compiler

import (
	"context"
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"golang-load-tester/internal"
)

// RequestFunctionWrapper wraps a RequestFunction with safety features
type RequestFunctionWrapper struct {
	requestFunc internal.RequestFunction
	timeout     time.Duration
	metadata    internal.FunctionMetadata
}

// NewRequestFunctionWrapper creates a new wrapper for a RequestFunction
func NewRequestFunctionWrapper(requestFunc internal.RequestFunction, timeout time.Duration) (*RequestFunctionWrapper, error) {
	if requestFunc == nil {
		return nil, fmt.Errorf("requestFunc cannot be nil")
	}

	if timeout <= 0 {
		timeout = 30 * time.Second // Default timeout
	}

	// Extract metadata safely
	metadata, err := extractMetadataSafely(requestFunc)
	if err != nil {
		return nil, fmt.Errorf("failed to extract metadata: %w", err)
	}

	return &RequestFunctionWrapper{
		requestFunc: requestFunc,
		timeout:     timeout,
		metadata:    metadata,
	}, nil
}

// GenerateRequest generates an HTTP request with timeout and panic recovery
func (w *RequestFunctionWrapper) GenerateRequest() (*http.Request, error) {
	// Create a context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), w.timeout)
	defer cancel()

	// Channel to receive the result
	resultChan := make(chan requestResult, 1)

	// Execute the function in a goroutine with panic recovery
	go func() {
		defer func() {
			if r := recover(); r != nil {
				resultChan <- requestResult{
					request: nil,
					err:     fmt.Errorf("panic in GenerateRequest: %v\nStack trace: %s", r, debug.Stack()),
				}
			}
		}()

		req, err := w.requestFunc.GenerateRequest()
		resultChan <- requestResult{
			request: req,
			err:     err,
		}
	}()

	// Wait for result or timeout
	select {
	case result := <-resultChan:
		return result.request, result.err
	case <-ctx.Done():
		return nil, fmt.Errorf("request generation timed out after %v", w.timeout)
	}
}

// GetMetadata returns the cached metadata
func (w *RequestFunctionWrapper) GetMetadata() internal.FunctionMetadata {
	return w.metadata
}

// SetTimeout updates the timeout for request generation
func (w *RequestFunctionWrapper) SetTimeout(timeout time.Duration) {
	if timeout > 0 {
		w.timeout = timeout
	}
}

// GetTimeout returns the current timeout
func (w *RequestFunctionWrapper) GetTimeout() time.Duration {
	return w.timeout
}

// requestResult holds the result of a request generation
type requestResult struct {
	request *http.Request
	err     error
}

// extractMetadataSafely extracts metadata from a RequestFunction with panic recovery
func extractMetadataSafely(requestFunc internal.RequestFunction) (internal.FunctionMetadata, error) {
	var metadata internal.FunctionMetadata
	var extractErr error

	// Channel to receive the result
	resultChan := make(chan bool, 1)

	// Execute metadata extraction in a goroutine with panic recovery
	go func() {
		defer func() {
			if r := recover(); r != nil {
				extractErr = fmt.Errorf("panic in GetMetadata: %v\nStack trace: %s", r, debug.Stack())
				resultChan <- false
				return
			}
			resultChan <- true
		}()

		metadata = requestFunc.GetMetadata()
	}()

	// Wait for result with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	select {
	case success := <-resultChan:
		if !success {
			return internal.FunctionMetadata{}, extractErr
		}
		return metadata, nil
	case <-ctx.Done():
		return internal.FunctionMetadata{}, fmt.Errorf("metadata extraction timed out")
	}
}

// SafeRequestFunction provides additional safety features for request functions
type SafeRequestFunction struct {
	wrapper    *RequestFunctionWrapper
	maxRetries int
	retryDelay time.Duration
	errorCount int
	lastError  error
	isHealthy  bool
}

// NewSafeRequestFunction creates a new safe request function wrapper
func NewSafeRequestFunction(requestFunc internal.RequestFunction, timeout time.Duration, maxRetries int) (*SafeRequestFunction, error) {
	wrapper, err := NewRequestFunctionWrapper(requestFunc, timeout)
	if err != nil {
		return nil, err
	}

	if maxRetries < 0 {
		maxRetries = 3 // Default max retries
	}

	return &SafeRequestFunction{
		wrapper:    wrapper,
		maxRetries: maxRetries,
		retryDelay: 100 * time.Millisecond,
		isHealthy:  true,
	}, nil
}

// GenerateRequest generates a request with retry logic
func (sf *SafeRequestFunction) GenerateRequest() (*http.Request, error) {
	var lastErr error

	for attempt := 0; attempt <= sf.maxRetries; attempt++ {
		req, err := sf.wrapper.GenerateRequest()
		if err == nil {
			// Success - reset error tracking
			sf.errorCount = 0
			sf.lastError = nil
			sf.isHealthy = true
			return req, nil
		}

		lastErr = err
		sf.errorCount++
		sf.lastError = err

		// Check if we should mark as unhealthy
		if sf.errorCount >= 5 {
			sf.isHealthy = false
		}

		// Don't retry on the last attempt
		if attempt < sf.maxRetries {
			time.Sleep(sf.retryDelay)
		}
	}

	return nil, fmt.Errorf("failed after %d attempts, last error: %w", sf.maxRetries+1, lastErr)
}

// GetMetadata returns metadata from the wrapper
func (sf *SafeRequestFunction) GetMetadata() internal.FunctionMetadata {
	return sf.wrapper.GetMetadata()
}

// IsHealthy returns whether the function is currently healthy
func (sf *SafeRequestFunction) IsHealthy() bool {
	return sf.isHealthy
}

// GetErrorCount returns the current error count
func (sf *SafeRequestFunction) GetErrorCount() int {
	return sf.errorCount
}

// GetLastError returns the last error encountered
func (sf *SafeRequestFunction) GetLastError() error {
	return sf.lastError
}

// Reset resets the error tracking
func (sf *SafeRequestFunction) Reset() {
	sf.errorCount = 0
	sf.lastError = nil
	sf.isHealthy = true
}

// SetRetryDelay sets the delay between retries
func (sf *SafeRequestFunction) SetRetryDelay(delay time.Duration) {
	if delay > 0 {
		sf.retryDelay = delay
	}
}
