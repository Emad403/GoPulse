package models

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	"golang-load-tester/internal"
)

// ValidationError represents a validation error with field information
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error for field '%s': %s", e.Field, e.Message)
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return "no validation errors"
	}
	if len(e) == 1 {
		return e[0].Error()
	}
	return fmt.Sprintf("multiple validation errors: %d errors found", len(e))
}

// ValidateTestConfig validates all fields in a TestConfig struct
func ValidateTestConfig(config internal.TestConfig) error {
	var errors ValidationErrors

	// Validate Duration
	if config.Duration <= 0 {
		errors = append(errors, ValidationError{
			Field:   "duration",
			Message: "must be greater than 0",
		})
	}
	if config.Duration > 24*time.Hour {
		errors = append(errors, ValidationError{
			Field:   "duration",
			Message: "cannot exceed 24 hours",
		})
	}

	// Validate RequestsPerSecond
	if config.RequestsPerSecond <= 0 {
		errors = append(errors, ValidationError{
			Field:   "requestsPerSecond",
			Message: "must be greater than 0",
		})
	}
	if config.RequestsPerSecond > 10000 {
		errors = append(errors, ValidationError{
			Field:   "requestsPerSecond",
			Message: "cannot exceed 10000 requests per second",
		})
	}

	// Validate RampUpSpeed
	if config.RampUpSpeed < 0 {
		errors = append(errors, ValidationError{
			Field:   "rampUpSpeed",
			Message: "cannot be negative",
		})
	}
	if config.RampUpSpeed > config.RequestsPerSecond {
		errors = append(errors, ValidationError{
			Field:   "rampUpSpeed",
			Message: "cannot exceed target requests per second",
		})
	}

	// Validate RampUpInterval
	if config.RampUpInterval < 0 {
		errors = append(errors, ValidationError{
			Field:   "rampUpInterval",
			Message: "cannot be negative",
		})
	}
	if config.RampUpInterval > config.Duration {
		errors = append(errors, ValidationError{
			Field:   "rampUpInterval",
			Message: "cannot exceed test duration",
		})
	}

	// Validate MetricInterval
	if config.MetricInterval <= 0 {
		errors = append(errors, ValidationError{
			Field:   "metricInterval",
			Message: "must be greater than 0",
		})
	}
	if config.MetricInterval > config.Duration {
		errors = append(errors, ValidationError{
			Field:   "metricInterval",
			Message: "cannot exceed test duration",
		})
	}

	// Validate TargetURL
	if config.TargetURL == "" {
		errors = append(errors, ValidationError{
			Field:   "targetURL",
			Message: "cannot be empty",
		})
	} else {
		if err := ValidateURL(config.TargetURL); err != nil {
			errors = append(errors, ValidationError{
				Field:   "targetURL",
				Message: err.Error(),
			})
		}
	}

	if len(errors) > 0 {
		return errors
	}
	return nil
}

// ValidateURL validates that a string is a valid HTTP/HTTPS URL
func ValidateURL(urlStr string) error {
	if urlStr == "" {
		return errors.New("URL cannot be empty")
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}

	if parsedURL.Scheme == "" {
		return errors.New("URL must include a scheme (http or https)")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("URL scheme must be http or https")
	}

	if parsedURL.Host == "" {
		return errors.New("URL must include a host")
	}

	return nil
}

// ValidateMetricsData validates a MetricsData struct
func ValidateMetricsData(data internal.MetricsData) error {
	var errors ValidationErrors

	// Validate RequestCount
	if data.RequestCount < 0 {
		errors = append(errors, ValidationError{
			Field:   "requestCount",
			Message: "cannot be negative",
		})
	}

	// Validate SuccessRate
	if data.SuccessRate < 0 || data.SuccessRate > 100 {
		errors = append(errors, ValidationError{
			Field:   "successRate",
			Message: "must be between 0 and 100",
		})
	}

	// Validate CurrentRPS
	if data.CurrentRPS < 0 {
		errors = append(errors, ValidationError{
			Field:   "currentRPS",
			Message: "cannot be negative",
		})
	}

	// Validate response times
	if data.AvgResponseTime < 0 {
		errors = append(errors, ValidationError{
			Field:   "avgResponseTime",
			Message: "cannot be negative",
		})
	}

	if data.MinResponseTime < 0 {
		errors = append(errors, ValidationError{
			Field:   "minResponseTime",
			Message: "cannot be negative",
		})
	}

	if data.MaxResponseTime < 0 {
		errors = append(errors, ValidationError{
			Field:   "maxResponseTime",
			Message: "cannot be negative",
		})
	}

	if data.MinResponseTime > 0 && data.MaxResponseTime > 0 && data.MinResponseTime > data.MaxResponseTime {
		errors = append(errors, ValidationError{
			Field:   "minResponseTime",
			Message: "cannot be greater than maxResponseTime",
		})
	}

	// Validate ErrorCount
	if data.ErrorCount < 0 {
		errors = append(errors, ValidationError{
			Field:   "errorCount",
			Message: "cannot be negative",
		})
	}

	if data.ErrorCount > data.RequestCount {
		errors = append(errors, ValidationError{
			Field:   "errorCount",
			Message: "cannot exceed total request count",
		})
	}

	// Validate Timestamp
	if data.Timestamp.IsZero() {
		errors = append(errors, ValidationError{
			Field:   "timestamp",
			Message: "cannot be zero",
		})
	}

	if len(errors) > 0 {
		return errors
	}
	return nil
}

// ValidateTestResults validates a TestResults struct
func ValidateTestResults(results internal.TestResults) error {
	var errors ValidationErrors

	// Validate TestID
	if results.TestID == "" {
		errors = append(errors, ValidationError{
			Field:   "testId",
			Message: "cannot be empty",
		})
	}

	// Validate Config
	if err := ValidateTestConfig(results.Config); err != nil {
		errors = append(errors, ValidationError{
			Field:   "config",
			Message: fmt.Sprintf("invalid test config: %v", err),
		})
	}

	// Validate timestamps
	if results.StartTime.IsZero() {
		errors = append(errors, ValidationError{
			Field:   "startTime",
			Message: "cannot be zero",
		})
	}

	if results.EndTime.IsZero() {
		errors = append(errors, ValidationError{
			Field:   "endTime",
			Message: "cannot be zero",
		})
	}

	if !results.StartTime.IsZero() && !results.EndTime.IsZero() && results.StartTime.After(results.EndTime) {
		errors = append(errors, ValidationError{
			Field:   "startTime",
			Message: "cannot be after endTime",
		})
	}

	// Validate request counts
	if results.TotalRequests < 0 {
		errors = append(errors, ValidationError{
			Field:   "totalRequests",
			Message: "cannot be negative",
		})
	}

	if results.SuccessfulReqs < 0 {
		errors = append(errors, ValidationError{
			Field:   "successfulRequests",
			Message: "cannot be negative",
		})
	}

	if results.FailedRequests < 0 {
		errors = append(errors, ValidationError{
			Field:   "failedRequests",
			Message: "cannot be negative",
		})
	}

	if results.SuccessfulReqs+results.FailedRequests != results.TotalRequests {
		errors = append(errors, ValidationError{
			Field:   "totalRequests",
			Message: "must equal sum of successful and failed requests",
		})
	}

	// Validate IntervalData
	for i, data := range results.IntervalData {
		if err := ValidateMetricsData(data); err != nil {
			errors = append(errors, ValidationError{
				Field:   fmt.Sprintf("intervalData[%d]", i),
				Message: fmt.Sprintf("invalid metrics data: %v", err),
			})
		}
	}

	if len(errors) > 0 {
		return errors
	}
	return nil
}
