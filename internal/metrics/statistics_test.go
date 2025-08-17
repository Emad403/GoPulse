package metrics

import (
	"testing"
	"time"
)

func TestNewStatistics(t *testing.T) {
	stats := NewStatistics()
	if stats == nil {
		t.Fatal("NewStatistics should return a non-nil statistics")
	}

	if stats.Count() != 0 {
		t.Errorf("Expected Count to be 0, got %d", stats.Count())
	}
}

func TestAddResponseTime(t *testing.T) {
	stats := NewStatistics()
	duration := 100 * time.Millisecond

	stats.AddResponseTime(duration)

	if stats.Count() != 1 {
		t.Errorf("Expected Count to be 1, got %d", stats.Count())
	}
}

func TestStatistics_GetPercentiles(t *testing.T) {
	stats := NewStatistics()

	// Add known durations
	durations := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond,
		60 * time.Millisecond,
		70 * time.Millisecond,
		80 * time.Millisecond,
		90 * time.Millisecond,
		100 * time.Millisecond,
	}

	for _, duration := range durations {
		stats.AddResponseTime(duration)
	}

	percentiles := []float64{50, 90, 95, 99}
	results := stats.GetPercentiles(percentiles)

	expectedResults := map[float64]time.Duration{
		50: 50 * time.Millisecond,
		90: 90 * time.Millisecond,
		95: 90 * time.Millisecond, // With 10 elements, 95th percentile is at index 9
		99: 90 * time.Millisecond, // With 10 elements, 99th percentile is at index 9
	}

	for percentile, expected := range expectedResults {
		if results[percentile] != expected {
			t.Errorf("Expected %fth percentile to be %v, got %v", percentile, expected, results[percentile])
		}
	}
}

func TestStatistics_GetPercentiles_EmptyData(t *testing.T) {
	stats := NewStatistics()
	percentiles := []float64{50, 90, 95, 99}
	results := stats.GetPercentiles(percentiles)

	for percentile, result := range results {
		if result != 0 {
			t.Errorf("Expected %fth percentile to be 0 for empty data, got %v", percentile, result)
		}
	}
}

func TestStatistics_GetStandardDeviation(t *testing.T) {
	stats := NewStatistics()

	// Add durations with known standard deviation
	durations := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		300 * time.Millisecond,
	}

	for _, duration := range durations {
		stats.AddResponseTime(duration)
	}

	stdDev := stats.GetStandardDeviation()

	// Expected standard deviation for [100, 200, 300] is approximately 81.65ms
	expectedStdDev := 81649999 * time.Nanosecond // Approximately 81.65ms
	tolerance := 1 * time.Millisecond

	if abs64(int64(stdDev-expectedStdDev)) > int64(tolerance) {
		t.Errorf("Expected standard deviation to be approximately %v, got %v", expectedStdDev, stdDev)
	}
}

func TestStatistics_GetStandardDeviation_EmptyData(t *testing.T) {
	stats := NewStatistics()
	stdDev := stats.GetStandardDeviation()

	if stdDev != 0 {
		t.Errorf("Expected standard deviation to be 0 for empty data, got %v", stdDev)
	}
}

func TestGetMedian(t *testing.T) {
	stats := NewStatistics()

	// Add odd number of durations
	durations := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond,
	}

	for _, duration := range durations {
		stats.AddResponseTime(duration)
	}

	median := stats.GetMedian()
	expected := 30 * time.Millisecond // Middle value

	if median != expected {
		t.Errorf("Expected median to be %v, got %v", expected, median)
	}
}

func TestStatistics_GetThroughputStats(t *testing.T) {
	stats := NewStatistics()
	totalRequests := 1000
	duration := 10 * time.Second

	throughputStats := stats.GetThroughputStats(totalRequests, duration)

	expectedRPS := 100.0 // 1000 requests / 10 seconds
	if throughputStats.AverageRPS != expectedRPS {
		t.Errorf("Expected AverageRPS to be %f, got %f", expectedRPS, throughputStats.AverageRPS)
	}

	if throughputStats.TotalRequests != totalRequests {
		t.Errorf("Expected TotalRequests to be %d, got %d", totalRequests, throughputStats.TotalRequests)
	}

	if throughputStats.Duration != duration {
		t.Errorf("Expected Duration to be %v, got %v", duration, throughputStats.Duration)
	}
}

func TestStatistics_GetThroughputStats_ZeroDuration(t *testing.T) {
	stats := NewStatistics()
	totalRequests := 1000
	duration := time.Duration(0)

	throughputStats := stats.GetThroughputStats(totalRequests, duration)

	if throughputStats.AverageRPS != 0 {
		t.Errorf("Expected AverageRPS to be 0 for zero duration, got %f", throughputStats.AverageRPS)
	}
}

func TestCalculateErrorStats(t *testing.T) {
	totalRequests := 1000
	successfulRequests := 800
	errors := []ErrorInfo{
		{Type: ErrorTypeTimeout, Message: "timeout"},
		{Type: ErrorTypeTimeout, Message: "timeout"},
		{Type: ErrorTypeNetwork, Message: "network error"},
		{Type: ErrorTypeHTTP, Message: "404 not found", StatusCode: 404},
		{Type: ErrorTypeUnknown, Message: "unknown error"},
	}

	errorStats := CalculateErrorStats(totalRequests, successfulRequests, errors)

	expectedTotalErrors := 200 // 1000 - 800
	if errorStats.TotalErrors != expectedTotalErrors {
		t.Errorf("Expected TotalErrors to be %d, got %d", expectedTotalErrors, errorStats.TotalErrors)
	}

	expectedErrorRate := 20.0 // 200/1000 * 100
	if errorStats.ErrorRate != expectedErrorRate {
		t.Errorf("Expected ErrorRate to be %f, got %f", expectedErrorRate, errorStats.ErrorRate)
	}

	if errorStats.TimeoutErrors != 2 {
		t.Errorf("Expected TimeoutErrors to be 2, got %d", errorStats.TimeoutErrors)
	}

	if errorStats.NetworkErrors != 1 {
		t.Errorf("Expected NetworkErrors to be 1, got %d", errorStats.NetworkErrors)
	}

	if errorStats.HTTPErrors != 1 {
		t.Errorf("Expected HTTPErrors to be 1, got %d", errorStats.HTTPErrors)
	}

	if errorStats.UnknownErrors != 1 {
		t.Errorf("Expected UnknownErrors to be 1, got %d", errorStats.UnknownErrors)
	}
}

func TestCalculateErrorStats_ZeroRequests(t *testing.T) {
	errorStats := CalculateErrorStats(0, 0, []ErrorInfo{})

	if errorStats.ErrorRate != 0 {
		t.Errorf("Expected ErrorRate to be 0 for zero requests, got %f", errorStats.ErrorRate)
	}
}

func TestStatistics_Reset(t *testing.T) {
	stats := NewStatistics()

	// Add some data
	stats.AddResponseTime(100 * time.Millisecond)
	stats.AddResponseTime(200 * time.Millisecond)

	if stats.Count() != 2 {
		t.Errorf("Expected Count to be 2 before reset, got %d", stats.Count())
	}

	// Reset
	stats.Reset()

	if stats.Count() != 0 {
		t.Errorf("Expected Count to be 0 after reset, got %d", stats.Count())
	}

	// Verify that percentiles return 0 after reset
	percentiles := stats.GetPercentiles([]float64{50})
	if percentiles[50] != 0 {
		t.Errorf("Expected 50th percentile to be 0 after reset, got %v", percentiles[50])
	}
}

func TestGetMinMaxAverage(t *testing.T) {
	stats := NewStatistics()

	durations := []time.Duration{
		50 * time.Millisecond,
		100 * time.Millisecond,
		150 * time.Millisecond,
		200 * time.Millisecond,
	}

	for _, duration := range durations {
		stats.AddResponseTime(duration)
	}

	min := stats.GetMin()
	if min != 50*time.Millisecond {
		t.Errorf("Expected min to be 50ms, got %v", min)
	}

	max := stats.GetMax()
	if max != 200*time.Millisecond {
		t.Errorf("Expected max to be 200ms, got %v", max)
	}

	avg := stats.GetAverage()
	expected := 125 * time.Millisecond // (50+100+150+200)/4
	if avg != expected {
		t.Errorf("Expected average to be %v, got %v", expected, avg)
	}
}

func TestGetMinMaxAverage_EmptyData(t *testing.T) {
	stats := NewStatistics()

	if stats.GetMin() != 0 {
		t.Errorf("Expected min to be 0 for empty data, got %v", stats.GetMin())
	}

	if stats.GetMax() != 0 {
		t.Errorf("Expected max to be 0 for empty data, got %v", stats.GetMax())
	}

	if stats.GetAverage() != 0 {
		t.Errorf("Expected average to be 0 for empty data, got %v", stats.GetAverage())
	}
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
