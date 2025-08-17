package models

import (
	"fmt"
	"time"

	"golang-load-tester/internal"
)

// ExampleUsage demonstrates how to use the validation functions
func ExampleUsage() {
	// Example 1: Valid configuration
	validConfig := internal.TestConfig{
		Duration:          30 * time.Second,
		RequestsPerSecond: 100,
		RampUpSpeed:       10,
		RampUpInterval:    5 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         "https://api.example.com/test",
	}

	if err := ValidateTestConfig(validConfig); err != nil {
		fmt.Printf("Validation failed: %v\n", err)
	} else {
		fmt.Println("Configuration is valid!")
	}

	// Example 2: Invalid configuration with multiple errors
	invalidConfig := internal.TestConfig{
		Duration:          0,   // Invalid: zero duration
		RequestsPerSecond: -50, // Invalid: negative RPS
		RampUpSpeed:       10,
		RampUpInterval:    5 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         "not-a-url", // Invalid: malformed URL
	}

	if err := ValidateTestConfig(invalidConfig); err != nil {
		fmt.Printf("Validation failed with multiple errors: %v\n", err)

		// Handle ValidationErrors specifically
		if validationErrs, ok := err.(ValidationErrors); ok {
			fmt.Println("Individual validation errors:")
			for _, validationErr := range validationErrs {
				fmt.Printf("  - Field '%s': %s\n", validationErr.Field, validationErr.Message)
			}
		}
	}

	// Example 3: Validate metrics data
	metricsData := internal.MetricsData{
		Timestamp:       time.Now(),
		RequestCount:    100,
		SuccessRate:     95.5,
		CurrentRPS:      50.0,
		AvgResponseTime: 100 * time.Millisecond,
		MinResponseTime: 50 * time.Millisecond,
		MaxResponseTime: 200 * time.Millisecond,
		ErrorCount:      5,
	}

	if err := ValidateMetricsData(metricsData); err != nil {
		fmt.Printf("Metrics validation failed: %v\n", err)
	} else {
		fmt.Println("Metrics data is valid!")
	}
}
