package metrics

import (
	"errors"
	"math"
	"testing"
	"time"
)

func abs(x float64) float64 {
	return math.Abs(x)
}

func TestNewCollector(t *testing.T) {
	collector := NewCollector()

	if collector == nil {
		t.Fatal("NewCollector should return a non-nil collector")
	}

	// Check initial state
	overall := collector.GetOverallMetrics()
	if overall.TotalRequests != 0 {
		t.Errorf("Expected TotalRequests to be 0, got %d", overall.TotalRequests)
	}

	interval := collector.GetIntervalMetrics()
	if interval.RequestCount != 0 {
		t.Errorf("Expected RequestCount to be 0, got %d", interval.RequestCount)
	}
}

func TestRecordRequest_SuccessfulRequest(t *testing.T) {
	collector := NewCollector()
	duration := 100 * time.Millisecond

	collector.RecordRequest(duration, 200, nil)

	overall := collector.GetOverallMetrics()
	if overall.TotalRequests != 1 {
		t.Errorf("Expected TotalRequests to be 1, got %d", overall.TotalRequests)
	}

	if overall.SuccessRate != 100.0 {
		t.Errorf("Expected SuccessRate to be 100.0, got %f", overall.SuccessRate)
	}

	if overall.AvgResponseTime != duration {
		t.Errorf("Expected AvgResponseTime to be %v, got %v", duration, overall.AvgResponseTime)
	}

	if overall.MinResponseTime != duration {
		t.Errorf("Expected MinResponseTime to be %v, got %v", duration, overall.MinResponseTime)
	}

	if overall.MaxResponseTime != duration {
		t.Errorf("Expected MaxResponseTime to be %v, got %v", duration, overall.MaxResponseTime)
	}
}

func TestRecordRequest_FailedRequest(t *testing.T) {
	collector := NewCollector()
	duration := 100 * time.Millisecond

	// Test with error
	collector.RecordRequest(duration, 200, errors.New("network error"))

	overall := collector.GetOverallMetrics()
	if overall.TotalRequests != 1 {
		t.Errorf("Expected TotalRequests to be 1, got %d", overall.TotalRequests)
	}

	if overall.SuccessRate != 0.0 {
		t.Errorf("Expected SuccessRate to be 0.0, got %f", overall.SuccessRate)
	}

	// Test with 4xx status code
	collector.ResetAll()
	collector.RecordRequest(duration, 404, nil)

	overall = collector.GetOverallMetrics()
	if overall.SuccessRate != 0.0 {
		t.Errorf("Expected SuccessRate to be 0.0 for 404 status, got %f", overall.SuccessRate)
	}

	// Test with 5xx status code
	collector.ResetAll()
	collector.RecordRequest(duration, 500, nil)

	overall = collector.GetOverallMetrics()
	if overall.SuccessRate != 0.0 {
		t.Errorf("Expected SuccessRate to be 0.0 for 500 status, got %f", overall.SuccessRate)
	}
}

func TestRecordRequest_MultipleRequests(t *testing.T) {
	collector := NewCollector()

	// Record multiple requests with different durations
	durations := []time.Duration{
		50 * time.Millisecond,
		100 * time.Millisecond,
		150 * time.Millisecond,
		200 * time.Millisecond,
	}

	for i, duration := range durations {
		statusCode := 200
		var err error
		// Make every other request fail
		if i%2 == 1 {
			statusCode = 500
		}
		collector.RecordRequest(duration, statusCode, err)
	}

	overall := collector.GetOverallMetrics()
	if overall.TotalRequests != 4 {
		t.Errorf("Expected TotalRequests to be 4, got %d", overall.TotalRequests)
	}

	expectedSuccessRate := 50.0 // 2 out of 4 requests successful
	if overall.SuccessRate != expectedSuccessRate {
		t.Errorf("Expected SuccessRate to be %f, got %f", expectedSuccessRate, overall.SuccessRate)
	}

	expectedAvgResponseTime := 125 * time.Millisecond // (50+100+150+200)/4
	if overall.AvgResponseTime != expectedAvgResponseTime {
		t.Errorf("Expected AvgResponseTime to be %v, got %v", expectedAvgResponseTime, overall.AvgResponseTime)
	}

	if overall.MinResponseTime != 50*time.Millisecond {
		t.Errorf("Expected MinResponseTime to be 50ms, got %v", overall.MinResponseTime)
	}

	if overall.MaxResponseTime != 200*time.Millisecond {
		t.Errorf("Expected MaxResponseTime to be 200ms, got %v", overall.MaxResponseTime)
	}
}

func TestGetIntervalMetrics(t *testing.T) {
	collector := NewCollector()

	// Record some requests
	collector.RecordRequest(100*time.Millisecond, 200, nil)
	collector.RecordRequest(200*time.Millisecond, 200, nil)
	collector.RecordRequest(300*time.Millisecond, 500, nil) // Failed request

	interval := collector.GetIntervalMetrics()

	if interval.RequestCount != 3 {
		t.Errorf("Expected RequestCount to be 3, got %d", interval.RequestCount)
	}

	expectedSuccessRate := 66.66666666666667 // 2 out of 3 successful
	if abs(interval.SuccessRate-expectedSuccessRate) > 0.0001 {
		t.Errorf("Expected SuccessRate to be %f, got %f", expectedSuccessRate, interval.SuccessRate)
	}

	expectedAvgResponseTime := 200 * time.Millisecond // (100+200+300)/3
	if interval.AvgResponseTime != expectedAvgResponseTime {
		t.Errorf("Expected AvgResponseTime to be %v, got %v", expectedAvgResponseTime, interval.AvgResponseTime)
	}

	if interval.CurrentRPS <= 0 {
		t.Errorf("Expected CurrentRPS to be positive, got %f", interval.CurrentRPS)
	}
}

func TestReset(t *testing.T) {
	collector := NewCollector()

	// Record some requests
	collector.RecordRequest(100*time.Millisecond, 200, nil)
	collector.RecordRequest(200*time.Millisecond, 200, nil)

	// Check that we have interval data
	interval := collector.GetIntervalMetrics()
	if interval.RequestCount != 2 {
		t.Errorf("Expected RequestCount to be 2 before reset, got %d", interval.RequestCount)
	}

	// Check that overall data is preserved
	overall := collector.GetOverallMetrics()
	if overall.TotalRequests != 2 {
		t.Errorf("Expected TotalRequests to be 2 before reset, got %d", overall.TotalRequests)
	}

	// Reset interval metrics
	collector.Reset()

	// Check that interval metrics are cleared
	interval = collector.GetIntervalMetrics()
	if interval.RequestCount != 0 {
		t.Errorf("Expected RequestCount to be 0 after reset, got %d", interval.RequestCount)
	}

	// Check that overall metrics are preserved
	overall = collector.GetOverallMetrics()
	if overall.TotalRequests != 2 {
		t.Errorf("Expected TotalRequests to be 2 after reset, got %d", overall.TotalRequests)
	}
}

func TestResetAll(t *testing.T) {
	collector := NewCollector()

	// Record some requests
	collector.RecordRequest(100*time.Millisecond, 200, nil)
	collector.RecordRequest(200*time.Millisecond, 200, nil)

	// Reset all metrics
	collector.ResetAll()

	// Check that all metrics are cleared
	overall := collector.GetOverallMetrics()
	if overall.TotalRequests != 0 {
		t.Errorf("Expected TotalRequests to be 0 after ResetAll, got %d", overall.TotalRequests)
	}

	interval := collector.GetIntervalMetrics()
	if interval.RequestCount != 0 {
		t.Errorf("Expected RequestCount to be 0 after ResetAll, got %d", interval.RequestCount)
	}
}

func TestGetPercentile(t *testing.T) {
	collector := NewCollector()

	// Record requests with known durations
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
		collector.RecordRequest(duration, 200, nil)
	}

	// Test different percentiles
	p50 := collector.GetPercentile(50)
	expectedP50 := 50 * time.Millisecond
	if p50 != expectedP50 {
		t.Errorf("Expected 50th percentile to be %v, got %v", expectedP50, p50)
	}

	p90 := collector.GetPercentile(90)
	expectedP90 := 90 * time.Millisecond
	if p90 != expectedP90 {
		t.Errorf("Expected 90th percentile to be %v, got %v", expectedP90, p90)
	}

	p95 := collector.GetPercentile(95)
	expectedP95 := 90 * time.Millisecond // With 10 elements, 95th percentile is at index 9 (90ms)
	if p95 != expectedP95 {
		t.Errorf("Expected 95th percentile to be %v, got %v", expectedP95, p95)
	}

	p99 := collector.GetPercentile(99)
	expectedP99 := 90 * time.Millisecond // With 10 elements, 99th percentile is at index 9 (90ms)
	if p99 != expectedP99 {
		t.Errorf("Expected 99th percentile to be %v, got %v", expectedP99, p99)
	}
}

func TestGetPercentile_EmptyData(t *testing.T) {
	collector := NewCollector()

	p50 := collector.GetPercentile(50)
	if p50 != 0 {
		t.Errorf("Expected 50th percentile to be 0 for empty data, got %v", p50)
	}
}

func TestGetPercentiles(t *testing.T) {
	collector := NewCollector()

	// Record requests with known durations
	durations := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond,
	}

	for _, duration := range durations {
		collector.RecordRequest(duration, 200, nil)
	}

	percentiles := collector.GetPercentiles([]float64{50, 90})

	if percentiles[50] != 30*time.Millisecond {
		t.Errorf("Expected 50th percentile to be 30ms, got %v", percentiles[50])
	}

	if percentiles[90] != 40*time.Millisecond {
		t.Errorf("Expected 90th percentile to be 40ms, got %v", percentiles[90])
	}
}

func TestGetStandardDeviation(t *testing.T) {
	collector := NewCollector()

	// Record requests with known durations
	durations := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		300 * time.Millisecond,
	}

	for _, duration := range durations {
		collector.RecordRequest(duration, 200, nil)
	}

	stdDev := collector.GetStandardDeviation()

	// Should be approximately 81.65ms
	if stdDev < 80*time.Millisecond || stdDev > 85*time.Millisecond {
		t.Errorf("Expected standard deviation to be around 81.65ms, got %v", stdDev)
	}
}

func TestGetErrorStats(t *testing.T) {
	collector := NewCollector()

	// Record successful requests
	collector.RecordRequest(100*time.Millisecond, 200, nil)
	collector.RecordRequest(100*time.Millisecond, 200, nil)

	// Record failed requests
	collector.RecordRequest(100*time.Millisecond, 404, nil)
	collector.RecordRequest(100*time.Millisecond, 500, nil)

	errorStats := collector.GetErrorStats()

	if errorStats.TotalErrors != 2 {
		t.Errorf("Expected TotalErrors to be 2, got %d", errorStats.TotalErrors)
	}

	expectedErrorRate := 50.0 // 2 out of 4 requests failed
	if errorStats.ErrorRate != expectedErrorRate {
		t.Errorf("Expected ErrorRate to be %f, got %f", expectedErrorRate, errorStats.ErrorRate)
	}

	if errorStats.HTTPErrors != 2 {
		t.Errorf("Expected HTTPErrors to be 2, got %d", errorStats.HTTPErrors)
	}
}

func TestGetThroughputStats(t *testing.T) {
	collector := NewCollector()

	// Record some requests
	for i := 0; i < 10; i++ {
		collector.RecordRequest(100*time.Millisecond, 200, nil)
	}

	throughputStats := collector.GetThroughputStats()

	if throughputStats.TotalRequests != 10 {
		t.Errorf("Expected TotalRequests to be 10, got %d", throughputStats.TotalRequests)
	}

	if throughputStats.AverageRPS <= 0 {
		t.Errorf("Expected AverageRPS to be positive, got %f", throughputStats.AverageRPS)
	}
}

func TestConcurrentAccess(t *testing.T) {
	collector := NewCollector()
	done := make(chan bool)

	// Start multiple goroutines recording requests
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				collector.RecordRequest(time.Duration(j)*time.Millisecond, 200, nil)
			}
			done <- true
		}()
	}

	// Start goroutines reading metrics
	for i := 0; i < 5; i++ {
		go func() {
			for j := 0; j < 50; j++ {
				collector.GetOverallMetrics()
				collector.GetIntervalMetrics()
				collector.GetPercentile(50)
			}
			done <- true
		}()
	}

	// Start goroutines resetting metrics
	for i := 0; i < 2; i++ {
		go func() {
			for j := 0; j < 10; j++ {
				time.Sleep(10 * time.Millisecond)
				collector.Reset()
			}
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 17; i++ {
		<-done
	}

	// Verify that we can still get metrics without panicking
	overall := collector.GetOverallMetrics()
	if overall.TotalRequests < 0 {
		t.Errorf("TotalRequests should not be negative: %d", overall.TotalRequests)
	}
}

func TestSetEndTime(t *testing.T) {
	collector := NewCollector()
	endTime := time.Now().Add(1 * time.Hour)

	collector.SetEndTime(endTime)

	overall := collector.GetOverallMetrics()
	if !overall.EndTime.Equal(endTime) {
		t.Errorf("Expected EndTime to be %v, got %v", endTime, overall.EndTime)
	}
}
