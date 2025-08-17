package metrics

import (
	"sync"
	"time"

	"golang-load-tester/internal"
)

// Collector implements the MetricsCollector interface with thread-safe operations
type Collector struct {
	mu sync.RWMutex

	// Overall metrics
	totalRequests     int
	successfulReqs    int
	failedRequests    int
	totalResponseTime time.Duration
	minResponseTime   time.Duration
	maxResponseTime   time.Duration
	startTime         time.Time
	endTime           time.Time

	// Interval metrics
	intervalRequests     int
	intervalSuccessful   int
	intervalResponseTime time.Duration
	intervalStartTime    time.Time

	// Statistics for advanced calculations
	overallStats  *Statistics
	intervalStats *Statistics

	// Error tracking
	errors []ErrorInfo
}

// NewCollector creates a new metrics collector
func NewCollector() *Collector {
	return &Collector{
		minResponseTime:   time.Duration(0),
		maxResponseTime:   time.Duration(0),
		startTime:         time.Now(),
		intervalStartTime: time.Now(),
		overallStats:      NewStatistics(),
		intervalStats:     NewStatistics(),
		errors:            make([]ErrorInfo, 0),
	}
}

// RecordRequest records metrics for a single request
func (c *Collector) RecordRequest(duration time.Duration, statusCode int, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Update overall metrics
	c.totalRequests++
	c.totalResponseTime += duration
	c.overallStats.AddResponseTime(duration)

	// Update min/max response times
	if c.minResponseTime == 0 || duration < c.minResponseTime {
		c.minResponseTime = duration
	}
	if duration > c.maxResponseTime {
		c.maxResponseTime = duration
	}

	// Check if request was successful (2xx status codes and no error)
	isSuccessful := err == nil && statusCode >= 200 && statusCode < 300
	if isSuccessful {
		c.successfulReqs++
		c.intervalSuccessful++
	} else {
		c.failedRequests++
		// Record error information
		errorInfo := c.categorizeError(err, statusCode)
		c.errors = append(c.errors, errorInfo)
	}

	// Update interval metrics
	c.intervalRequests++
	c.intervalResponseTime += duration
	c.intervalStats.AddResponseTime(duration)
}

// GetIntervalMetrics returns metrics for the current interval
func (c *Collector) GetIntervalMetrics() internal.IntervalMetrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	now := time.Now()
	intervalDuration := now.Sub(c.intervalStartTime)

	var successRate float64
	if c.intervalRequests > 0 {
		successRate = float64(c.intervalSuccessful) / float64(c.intervalRequests) * 100
	}

	var avgResponseTime time.Duration
	if c.intervalRequests > 0 {
		avgResponseTime = c.intervalResponseTime / time.Duration(c.intervalRequests)
	}

	var currentRPS float64
	if intervalDuration > 0 {
		currentRPS = float64(c.intervalRequests) / intervalDuration.Seconds()
	}

	return internal.IntervalMetrics{
		RequestCount:    c.intervalRequests,
		SuccessRate:     successRate,
		CurrentRPS:      currentRPS,
		AvgResponseTime: avgResponseTime,
		Timestamp:       now,
	}
}

// GetOverallMetrics returns cumulative metrics for the entire test
func (c *Collector) GetOverallMetrics() internal.OverallMetrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var successRate float64
	if c.totalRequests > 0 {
		successRate = float64(c.successfulReqs) / float64(c.totalRequests) * 100
	}

	var avgResponseTime time.Duration
	if c.totalRequests > 0 {
		avgResponseTime = c.totalResponseTime / time.Duration(c.totalRequests)
	}

	endTime := c.endTime
	if endTime.IsZero() {
		endTime = time.Now()
	}

	return internal.OverallMetrics{
		TotalRequests:   c.totalRequests,
		SuccessRate:     successRate,
		AvgResponseTime: avgResponseTime,
		MinResponseTime: c.minResponseTime,
		MaxResponseTime: c.maxResponseTime,
		StartTime:       c.startTime,
		EndTime:         endTime,
	}
}

// Reset clears interval metrics while preserving overall metrics
func (c *Collector) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.intervalRequests = 0
	c.intervalSuccessful = 0
	c.intervalResponseTime = 0
	c.intervalStartTime = time.Now()
	c.intervalStats.Reset()
}

// ResetAll clears all metrics (used for starting a new test)
func (c *Collector) ResetAll() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.totalRequests = 0
	c.successfulReqs = 0
	c.failedRequests = 0
	c.totalResponseTime = 0
	c.minResponseTime = 0
	c.maxResponseTime = 0
	c.startTime = time.Now()
	c.endTime = time.Time{}

	c.intervalRequests = 0
	c.intervalSuccessful = 0
	c.intervalResponseTime = 0
	c.intervalStartTime = time.Now()

	c.overallStats.Reset()
	c.intervalStats.Reset()
	c.errors = c.errors[:0] // Clear slice but keep capacity
}

// SetEndTime marks the end time for the test
func (c *Collector) SetEndTime(endTime time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.endTime = endTime
}

// GetPercentile calculates the response time percentile
func (c *Collector) GetPercentile(percentile float64) time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()

	percentiles := c.overallStats.GetPercentiles([]float64{percentile})
	return percentiles[percentile]
}

// GetPercentiles calculates multiple percentiles at once
func (c *Collector) GetPercentiles(percentiles []float64) map[float64]time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.overallStats.GetPercentiles(percentiles)
}

// GetStandardDeviation returns the standard deviation of response times
func (c *Collector) GetStandardDeviation() time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.overallStats.GetStandardDeviation()
}

// GetErrorStats returns comprehensive error statistics
func (c *Collector) GetErrorStats() ErrorStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return CalculateErrorStats(c.totalRequests, c.successfulReqs, c.errors)
}

// GetThroughputStats returns throughput statistics
func (c *Collector) GetThroughputStats() ThroughputStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	duration := time.Now().Sub(c.startTime)
	if !c.endTime.IsZero() {
		duration = c.endTime.Sub(c.startTime)
	}

	return c.overallStats.GetThroughputStats(c.totalRequests, duration)
}

// categorizeError categorizes an error based on its type and status code
func (c *Collector) categorizeError(err error, statusCode int) ErrorInfo {
	errorInfo := ErrorInfo{
		Timestamp:  time.Now(),
		StatusCode: statusCode,
	}

	if err != nil {
		errorInfo.Message = err.Error()
		// Simple error categorization - can be enhanced based on specific error types
		if statusCode == 0 {
			errorInfo.Type = ErrorTypeNetwork
		} else {
			errorInfo.Type = ErrorTypeTimeout
		}
	} else if statusCode >= 400 {
		errorInfo.Type = ErrorTypeHTTP
		errorInfo.Message = "HTTP error"
	} else {
		errorInfo.Type = ErrorTypeUnknown
		errorInfo.Message = "Unknown error"
	}

	return errorInfo
}
