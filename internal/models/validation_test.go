package models

import (
	"testing"
	"time"

	"golang-load-tester/internal"
)

func TestValidateTestConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  internal.TestConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: false,
		},
		{
			name: "zero duration",
			config: internal.TestConfig{
				Duration:          0,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "duration",
		},
		{
			name: "negative duration",
			config: internal.TestConfig{
				Duration:          -10 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "duration",
		},
		{
			name: "duration too long",
			config: internal.TestConfig{
				Duration:          25 * time.Hour,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "duration",
		},
		{
			name: "zero requests per second",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 0,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "requestsPerSecond",
		},
		{
			name: "negative requests per second",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: -100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "requestsPerSecond",
		},
		{
			name: "requests per second too high",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 15000,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "requestsPerSecond",
		},
		{
			name: "negative ramp up speed",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       -10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "rampUpSpeed",
		},
		{
			name: "ramp up speed exceeds RPS",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       150,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "rampUpSpeed",
		},
		{
			name: "negative ramp up interval",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    -5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "rampUpInterval",
		},
		{
			name: "ramp up interval exceeds duration",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    60 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "rampUpInterval",
		},
		{
			name: "zero metric interval",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    0,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "metricInterval",
		},
		{
			name: "metric interval exceeds duration",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    60 * time.Second,
				TargetURL:         "https://example.com",
			},
			wantErr: true,
			errMsg:  "metricInterval",
		},
		{
			name: "empty target URL",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "",
			},
			wantErr: true,
			errMsg:  "targetURL",
		},
		{
			name: "invalid target URL",
			config: internal.TestConfig{
				Duration:          30 * time.Second,
				RequestsPerSecond: 100,
				RampUpSpeed:       10,
				RampUpInterval:    5 * time.Second,
				MetricInterval:    1 * time.Second,
				TargetURL:         "not-a-url",
			},
			wantErr: true,
			errMsg:  "targetURL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTestConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTestConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil {
					t.Errorf("ValidateTestConfig() expected error containing %v, got nil", tt.errMsg)
					return
				}
				// Check if it's a ValidationErrors type and contains the field
				if validationErrs, ok := err.(ValidationErrors); ok {
					found := false
					for _, validationErr := range validationErrs {
						if validationErr.Field == tt.errMsg {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("ValidateTestConfig() error = %v, expected to contain field %v", err, tt.errMsg)
					}
				} else if !containsString(err.Error(), tt.errMsg) {
					t.Errorf("ValidateTestConfig() error = %v, expected to contain %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{
			name:    "valid HTTP URL",
			url:     "http://example.com",
			wantErr: false,
		},
		{
			name:    "valid HTTPS URL",
			url:     "https://example.com",
			wantErr: false,
		},
		{
			name:    "valid URL with path",
			url:     "https://example.com/api/test",
			wantErr: false,
		},
		{
			name:    "valid URL with query params",
			url:     "https://example.com/api?param=value",
			wantErr: false,
		},
		{
			name:    "empty URL",
			url:     "",
			wantErr: true,
		},
		{
			name:    "URL without scheme",
			url:     "example.com",
			wantErr: true,
		},
		{
			name:    "URL with invalid scheme",
			url:     "ftp://example.com",
			wantErr: true,
		},
		{
			name:    "URL without host",
			url:     "https://",
			wantErr: true,
		},
		{
			name:    "malformed URL",
			url:     "https://[invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateURL(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateURL() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateMetricsData(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		data    internal.MetricsData
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid metrics data",
			data: internal.MetricsData{
				Timestamp:       now,
				RequestCount:    100,
				SuccessRate:     95.5,
				CurrentRPS:      50.0,
				AvgResponseTime: 100 * time.Millisecond,
				MinResponseTime: 50 * time.Millisecond,
				MaxResponseTime: 200 * time.Millisecond,
				ErrorCount:      5,
			},
			wantErr: false,
		},
		{
			name: "negative request count",
			data: internal.MetricsData{
				Timestamp:       now,
				RequestCount:    -1,
				SuccessRate:     95.5,
				CurrentRPS:      50.0,
				AvgResponseTime: 100 * time.Millisecond,
				MinResponseTime: 50 * time.Millisecond,
				MaxResponseTime: 200 * time.Millisecond,
				ErrorCount:      5,
			},
			wantErr: true,
			errMsg:  "requestCount",
		},
		{
			name: "success rate below 0",
			data: internal.MetricsData{
				Timestamp:       now,
				RequestCount:    100,
				SuccessRate:     -1.0,
				CurrentRPS:      50.0,
				AvgResponseTime: 100 * time.Millisecond,
				MinResponseTime: 50 * time.Millisecond,
				MaxResponseTime: 200 * time.Millisecond,
				ErrorCount:      5,
			},
			wantErr: true,
			errMsg:  "successRate",
		},
		{
			name: "success rate above 100",
			data: internal.MetricsData{
				Timestamp:       now,
				RequestCount:    100,
				SuccessRate:     101.0,
				CurrentRPS:      50.0,
				AvgResponseTime: 100 * time.Millisecond,
				MinResponseTime: 50 * time.Millisecond,
				MaxResponseTime: 200 * time.Millisecond,
				ErrorCount:      5,
			},
			wantErr: true,
			errMsg:  "successRate",
		},
		{
			name: "negative current RPS",
			data: internal.MetricsData{
				Timestamp:       now,
				RequestCount:    100,
				SuccessRate:     95.5,
				CurrentRPS:      -1.0,
				AvgResponseTime: 100 * time.Millisecond,
				MinResponseTime: 50 * time.Millisecond,
				MaxResponseTime: 200 * time.Millisecond,
				ErrorCount:      5,
			},
			wantErr: true,
			errMsg:  "currentRPS",
		},
		{
			name: "min response time greater than max",
			data: internal.MetricsData{
				Timestamp:       now,
				RequestCount:    100,
				SuccessRate:     95.5,
				CurrentRPS:      50.0,
				AvgResponseTime: 100 * time.Millisecond,
				MinResponseTime: 300 * time.Millisecond,
				MaxResponseTime: 200 * time.Millisecond,
				ErrorCount:      5,
			},
			wantErr: true,
			errMsg:  "minResponseTime",
		},
		{
			name: "error count exceeds request count",
			data: internal.MetricsData{
				Timestamp:       now,
				RequestCount:    100,
				SuccessRate:     95.5,
				CurrentRPS:      50.0,
				AvgResponseTime: 100 * time.Millisecond,
				MinResponseTime: 50 * time.Millisecond,
				MaxResponseTime: 200 * time.Millisecond,
				ErrorCount:      150,
			},
			wantErr: true,
			errMsg:  "errorCount",
		},
		{
			name: "zero timestamp",
			data: internal.MetricsData{
				Timestamp:       time.Time{},
				RequestCount:    100,
				SuccessRate:     95.5,
				CurrentRPS:      50.0,
				AvgResponseTime: 100 * time.Millisecond,
				MinResponseTime: 50 * time.Millisecond,
				MaxResponseTime: 200 * time.Millisecond,
				ErrorCount:      5,
			},
			wantErr: true,
			errMsg:  "timestamp",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateMetricsData(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateMetricsData() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil {
					t.Errorf("ValidateMetricsData() expected error containing %v, got nil", tt.errMsg)
					return
				}
				// Check if it's a ValidationErrors type and contains the field
				if validationErrs, ok := err.(ValidationErrors); ok {
					found := false
					for _, validationErr := range validationErrs {
						if validationErr.Field == tt.errMsg {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("ValidateMetricsData() error = %v, expected to contain field %v", err, tt.errMsg)
					}
				} else if !containsString(err.Error(), tt.errMsg) {
					t.Errorf("ValidateMetricsData() error = %v, expected to contain %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestValidateTestResults(t *testing.T) {
	now := time.Now()
	validConfig := internal.TestConfig{
		Duration:          30 * time.Second,
		RequestsPerSecond: 100,
		RampUpSpeed:       10,
		RampUpInterval:    5 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         "https://example.com",
	}

	tests := []struct {
		name    string
		results internal.TestResults
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid test results",
			results: internal.TestResults{
				TestID:         "test-123",
				Config:         validConfig,
				StartTime:      now,
				EndTime:        now.Add(30 * time.Second),
				TotalRequests:  100,
				SuccessfulReqs: 95,
				FailedRequests: 5,
				OverallMetrics: internal.OverallMetrics{
					TotalRequests:   100,
					SuccessRate:     95.0,
					AvgResponseTime: 100 * time.Millisecond,
					MinResponseTime: 50 * time.Millisecond,
					MaxResponseTime: 200 * time.Millisecond,
					StartTime:       now,
					EndTime:         now.Add(30 * time.Second),
				},
				IntervalData: []internal.MetricsData{
					{
						Timestamp:       now,
						RequestCount:    50,
						SuccessRate:     96.0,
						CurrentRPS:      50.0,
						AvgResponseTime: 95 * time.Millisecond,
						MinResponseTime: 50 * time.Millisecond,
						MaxResponseTime: 150 * time.Millisecond,
						ErrorCount:      2,
					},
				},
			},
			wantErr: false,
		},
		{
			name: "empty test ID",
			results: internal.TestResults{
				TestID:         "",
				Config:         validConfig,
				StartTime:      now,
				EndTime:        now.Add(30 * time.Second),
				TotalRequests:  100,
				SuccessfulReqs: 95,
				FailedRequests: 5,
			},
			wantErr: true,
			errMsg:  "testId",
		},
		{
			name: "start time after end time",
			results: internal.TestResults{
				TestID:         "test-123",
				Config:         validConfig,
				StartTime:      now.Add(30 * time.Second),
				EndTime:        now,
				TotalRequests:  100,
				SuccessfulReqs: 95,
				FailedRequests: 5,
			},
			wantErr: true,
			errMsg:  "startTime",
		},
		{
			name: "mismatched request counts",
			results: internal.TestResults{
				TestID:         "test-123",
				Config:         validConfig,
				StartTime:      now,
				EndTime:        now.Add(30 * time.Second),
				TotalRequests:  100,
				SuccessfulReqs: 95,
				FailedRequests: 10, // Should be 5 to match total
			},
			wantErr: true,
			errMsg:  "totalRequests",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTestResults(tt.results)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTestResults() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err == nil {
					t.Errorf("ValidateTestResults() expected error containing %v, got nil", tt.errMsg)
					return
				}
				// Check if it's a ValidationErrors type and contains the field
				if validationErrs, ok := err.(ValidationErrors); ok {
					found := false
					for _, validationErr := range validationErrs {
						if validationErr.Field == tt.errMsg {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("ValidateTestResults() error = %v, expected to contain field %v", err, tt.errMsg)
					}
				} else if !containsString(err.Error(), tt.errMsg) {
					t.Errorf("ValidateTestResults() error = %v, expected to contain %v", err, tt.errMsg)
				}
			}
		})
	}
}

func TestValidationErrors(t *testing.T) {
	t.Run("single validation error", func(t *testing.T) {
		err := ValidationError{Field: "testField", Message: "test message"}
		expected := "validation error for field 'testField': test message"
		if err.Error() != expected {
			t.Errorf("ValidationError.Error() = %v, want %v", err.Error(), expected)
		}
	})

	t.Run("multiple validation errors", func(t *testing.T) {
		errors := ValidationErrors{
			{Field: "field1", Message: "message1"},
			{Field: "field2", Message: "message2"},
		}
		result := errors.Error()
		if !containsString(result, "multiple validation errors") {
			t.Errorf("ValidationErrors.Error() = %v, expected to contain 'multiple validation errors'", result)
		}
	})

	t.Run("empty validation errors", func(t *testing.T) {
		errors := ValidationErrors{}
		expected := "no validation errors"
		if errors.Error() != expected {
			t.Errorf("ValidationErrors.Error() = %v, want %v", errors.Error(), expected)
		}
	})
}

// Helper function to check if a string contains a substring
func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
