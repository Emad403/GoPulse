package metrics

import (
	"math"
	"sort"
	"time"
)

// Statistics provides advanced statistical calculations for metrics
type Statistics struct {
	responseTimes []time.Duration
}

// NewStatistics creates a new Statistics instance
func NewStatistics() *Statistics {
	return &Statistics{
		responseTimes: make([]time.Duration, 0),
	}
}

// AddResponseTime adds a response time to the statistics
func (s *Statistics) AddResponseTime(duration time.Duration) {
	s.responseTimes = append(s.responseTimes, duration)
}

// GetPercentiles calculates multiple percentiles at once for efficiency
func (s *Statistics) GetPercentiles(percentiles []float64) map[float64]time.Duration {
	if len(s.responseTimes) == 0 {
		result := make(map[float64]time.Duration)
		for _, p := range percentiles {
			result[p] = 0
		}
		return result
	}

	// Create a copy and sort it
	times := make([]time.Duration, len(s.responseTimes))
	copy(times, s.responseTimes)
	sort.Slice(times, func(i, j int) bool {
		return times[i] < times[j]
	})

	result := make(map[float64]time.Duration)
	for _, percentile := range percentiles {
		index := int(float64(len(times)-1) * percentile / 100.0)
		if index < 0 {
			index = 0
		}
		if index >= len(times) {
			index = len(times) - 1
		}
		result[percentile] = times[index]
	}

	return result
}

// GetStandardDeviation calculates the standard deviation of response times
func (s *Statistics) GetStandardDeviation() time.Duration {
	if len(s.responseTimes) == 0 {
		return 0
	}

	// Calculate mean
	var sum time.Duration
	for _, duration := range s.responseTimes {
		sum += duration
	}
	mean := sum / time.Duration(len(s.responseTimes))

	// Calculate variance
	var variance float64
	for _, duration := range s.responseTimes {
		diff := float64(duration - mean)
		variance += diff * diff
	}
	variance /= float64(len(s.responseTimes))

	return time.Duration(math.Sqrt(variance))
}

// GetMedian returns the median response time
func (s *Statistics) GetMedian() time.Duration {
	percentiles := s.GetPercentiles([]float64{50})
	return percentiles[50]
}

// GetThroughputStats calculates throughput statistics
func (s *Statistics) GetThroughputStats(totalRequests int, duration time.Duration) ThroughputStats {
	if duration == 0 {
		return ThroughputStats{}
	}

	avgRPS := float64(totalRequests) / duration.Seconds()

	return ThroughputStats{
		AverageRPS:    avgRPS,
		TotalRequests: totalRequests,
		Duration:      duration,
	}
}

// ThroughputStats holds throughput-related statistics
type ThroughputStats struct {
	AverageRPS    float64       `json:"averageRPS"`
	TotalRequests int           `json:"totalRequests"`
	Duration      time.Duration `json:"duration"`
}

// ErrorStats holds error-related statistics
type ErrorStats struct {
	TotalErrors   int     `json:"totalErrors"`
	ErrorRate     float64 `json:"errorRate"`
	TimeoutErrors int     `json:"timeoutErrors"`
	NetworkErrors int     `json:"networkErrors"`
	HTTPErrors    int     `json:"httpErrors"`
	UnknownErrors int     `json:"unknownErrors"`
}

// CalculateErrorStats calculates comprehensive error statistics
func CalculateErrorStats(totalRequests, successfulRequests int, errors []ErrorInfo) ErrorStats {
	totalErrors := totalRequests - successfulRequests
	errorRate := 0.0
	if totalRequests > 0 {
		errorRate = float64(totalErrors) / float64(totalRequests) * 100
	}

	stats := ErrorStats{
		TotalErrors: totalErrors,
		ErrorRate:   errorRate,
	}

	// Categorize errors
	for _, err := range errors {
		switch err.Type {
		case ErrorTypeTimeout:
			stats.TimeoutErrors++
		case ErrorTypeNetwork:
			stats.NetworkErrors++
		case ErrorTypeHTTP:
			stats.HTTPErrors++
		default:
			stats.UnknownErrors++
		}
	}

	return stats
}

// ErrorType represents different types of errors
type ErrorType int

const (
	ErrorTypeUnknown ErrorType = iota
	ErrorTypeTimeout
	ErrorTypeNetwork
	ErrorTypeHTTP
)

// ErrorInfo holds information about an error
type ErrorInfo struct {
	Type       ErrorType `json:"type"`
	Message    string    `json:"message"`
	StatusCode int       `json:"statusCode,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}

// Reset clears all statistics data
func (s *Statistics) Reset() {
	s.responseTimes = s.responseTimes[:0] // Clear slice but keep capacity
}

// Count returns the number of recorded response times
func (s *Statistics) Count() int {
	return len(s.responseTimes)
}

// GetMin returns the minimum response time
func (s *Statistics) GetMin() time.Duration {
	if len(s.responseTimes) == 0 {
		return 0
	}

	min := s.responseTimes[0]
	for _, duration := range s.responseTimes {
		if duration < min {
			min = duration
		}
	}
	return min
}

// GetMax returns the maximum response time
func (s *Statistics) GetMax() time.Duration {
	if len(s.responseTimes) == 0 {
		return 0
	}

	max := s.responseTimes[0]
	for _, duration := range s.responseTimes {
		if duration > max {
			max = duration
		}
	}
	return max
}

// GetAverage returns the average response time
func (s *Statistics) GetAverage() time.Duration {
	if len(s.responseTimes) == 0 {
		return 0
	}

	var sum time.Duration
	for _, duration := range s.responseTimes {
		sum += duration
	}
	return sum / time.Duration(len(s.responseTimes))
}
