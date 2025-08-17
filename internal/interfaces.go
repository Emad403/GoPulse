package internal

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// LoadTestEngine defines the interface for executing load tests
type LoadTestEngine interface {
	StartTest(config TestConfig, requestFunc RequestFunction) error
	StopTest() error
	GetMetrics() Metrics
	IsRunning() bool
}

// MetricsCollector defines the interface for collecting and aggregating metrics
type MetricsCollector interface {
	RecordRequest(duration time.Duration, statusCode int, err error)
	GetIntervalMetrics() IntervalMetrics
	GetOverallMetrics() OverallMetrics
	Reset()
}

// RequestFunction defines the interface for generating HTTP requests
type RequestFunction interface {
	GenerateRequest() (*http.Request, error)
	GetMetadata() FunctionMetadata
}

// TestConfig holds the configuration for a load test
type TestConfig struct {
	Duration          time.Duration `json:"duration"`
	RequestsPerSecond int           `json:"requestsPerSecond"`
	RampUpSpeed       int           `json:"rampUpSpeed"`
	RampUpInterval    time.Duration `json:"rampUpInterval"`
	MetricInterval    time.Duration `json:"metricInterval"`
	TargetURL         string        `json:"targetURL"`
	CustomFunction    string        `json:"customFunction,omitempty"`
}

// IntervalMetrics represents metrics for a specific time interval
type IntervalMetrics struct {
	RequestCount    int           `json:"requestCount"`
	SuccessRate     float64       `json:"successRate"`
	CurrentRPS      float64       `json:"currentRPS"`
	AvgResponseTime time.Duration `json:"avgResponseTime"`
	Timestamp       time.Time     `json:"timestamp"`
}

// OverallMetrics represents cumulative metrics for the entire test
type OverallMetrics struct {
	TotalRequests   int           `json:"totalRequests"`
	SuccessRate     float64       `json:"successRate"`
	AvgResponseTime time.Duration `json:"avgResponseTime"`
	MinResponseTime time.Duration `json:"minResponseTime"`
	MaxResponseTime time.Duration `json:"maxResponseTime"`
	StartTime       time.Time     `json:"startTime"`
	EndTime         time.Time     `json:"endTime"`
}

// Metrics combines interval and overall metrics
type Metrics struct {
	Interval IntervalMetrics `json:"interval"`
	Overall  OverallMetrics  `json:"overall"`
}

// FunctionMetadata provides information about a request function
type FunctionMetadata struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	HTTPMethod  string `json:"httpMethod"`
	ContentType string `json:"contentType"`
}

// TestStatus represents the current status of a load test
type TestStatus struct {
	IsRunning   bool          `json:"isRunning"`
	StartTime   time.Time     `json:"startTime,omitempty"`
	ElapsedTime time.Duration `json:"elapsedTime"`
	Progress    float64       `json:"progress"`
}

// TestResults holds the complete results of a finished test
type TestResults struct {
	TestID         string         `json:"testId"`
	Config         TestConfig     `json:"config"`
	StartTime      time.Time      `json:"startTime"`
	EndTime        time.Time      `json:"endTime"`
	TotalRequests  int            `json:"totalRequests"`
	SuccessfulReqs int            `json:"successfulRequests"`
	FailedRequests int            `json:"failedRequests"`
	OverallMetrics OverallMetrics `json:"overallMetrics"`
	IntervalData   []MetricsData  `json:"intervalData"`
}

// WebSocketManager defines the interface for managing WebSocket connections
type WebSocketManager interface {
	Start()
	Stop()
	AddClient(conn *websocket.Conn) string
	RemoveClient(clientID string)
	BroadcastMetrics(metrics IntervalMetrics)
	BroadcastStatus(status TestStatus)
	GetClientCount() int
}

// MetricsData represents metrics data for visualization
type MetricsData struct {
	Timestamp       time.Time     `json:"timestamp"`
	RequestCount    int           `json:"requestCount"`
	SuccessRate     float64       `json:"successRate"`
	CurrentRPS      float64       `json:"currentRPS"`
	AvgResponseTime time.Duration `json:"avgResponseTime"`
	MinResponseTime time.Duration `json:"minResponseTime"`
	MaxResponseTime time.Duration `json:"maxResponseTime"`
	ErrorCount      int           `json:"errorCount"`
}
