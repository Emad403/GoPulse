# Design Document

## Overview

The Go Load Testing Application is a web-based tool that provides comprehensive load testing capabilities with real-time monitoring and visualization. The application consists of a Go backend that handles test execution and metrics collection, and a web frontend that provides an intuitive interface for configuration, monitoring, and results visualization.

The system supports dynamic request generation through uploadable Go functions, allowing users to create complex, randomized request payloads for realistic load testing scenarios.

## Architecture

The application follows a modular architecture with clear separation of concerns:

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Web Frontend  │    │  Load Test      │    │  Custom Request │
│   (HTML/JS/CSS) │◄──►│  Engine         │◄──►│  Functions      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP Server   │    │  Metrics        │    │  Function       │
│   (Gin/Fiber)   │    │  Collector      │    │  Compiler       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   WebSocket     │    │  Data Storage   │    │  Go Plugin      │
│   Manager       │    │  (In-Memory)    │    │  System         │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### Key Architectural Decisions

1. **Embedded Web Server**: Use Go's built-in HTTP server with Gin framework for REST API and static file serving
2. **WebSocket Communication**: Real-time metrics updates using WebSocket connections
3. **Plugin System**: Dynamic loading of user-provided request functions using Go's plugin system
4. **In-Memory Storage**: Store test results and metrics in memory with optional persistence
5. **Concurrent Execution**: Goroutine-based load generation with rate limiting

## Components and Interfaces

### 1. Web Server Component

**Purpose**: Serves the web UI and provides REST API endpoints

**Key Interfaces**:
```go
type WebServer interface {
    Start(port int) error
    Stop() error
    RegisterRoutes()
}

type TestController interface {
    StartTest(config TestConfig) error
    StopTest() error
    GetStatus() TestStatus
    GetResults() TestResults
}
```

**Responsibilities**:
- Serve static web assets (HTML, CSS, JS)
- Handle REST API requests for test configuration
- Manage WebSocket connections for real-time updates
- File upload handling for custom request functions

### 2. Load Test Engine

**Purpose**: Executes load tests with specified parameters and collects metrics

**Key Interfaces**:
```go
type LoadTestEngine interface {
    StartTest(config TestConfig, requestFunc RequestFunction) error
    StopTest() error
    GetMetrics() Metrics
}

type RequestFunction interface {
    GenerateRequest() (*http.Request, error)
}

type TestConfig struct {
    Duration          time.Duration
    RequestsPerSecond int
    RampUpSpeed       int
    RampUpInterval    time.Duration
    MetricInterval    time.Duration
    TargetURL         string
}
```

**Responsibilities**:
- Manage test lifecycle (start, stop, pause)
- Control request rate and ramp-up behavior
- Execute HTTP requests using custom functions
- Collect response metrics (latency, status codes, errors)

### 3. Metrics Collector

**Purpose**: Aggregates and processes performance metrics

**Key Interfaces**:
```go
type MetricsCollector interface {
    RecordRequest(duration time.Duration, statusCode int, err error)
    GetIntervalMetrics() IntervalMetrics
    GetOverallMetrics() OverallMetrics
    Reset()
}

type IntervalMetrics struct {
    RequestCount    int
    SuccessRate     float64
    CurrentRPS      float64
    AvgResponseTime time.Duration
    Timestamp       time.Time
}

type OverallMetrics struct {
    TotalRequests   int
    SuccessRate     float64
    AvgResponseTime time.Duration
    MinResponseTime time.Duration
    MaxResponseTime time.Duration
    StartTime       time.Time
    EndTime         time.Time
}
```

**Responsibilities**:
- Track request/response statistics
- Calculate success rates and response time percentiles
- Provide interval-based and cumulative metrics
- Thread-safe metric aggregation

### 4. Function Compiler and Loader

**Purpose**: Compiles and loads user-provided request generation functions

**Key Interfaces**:
```go
type FunctionCompiler interface {
    CompileFunction(sourceCode string) (RequestFunction, error)
    ValidateFunction(sourceCode string) error
}

type RequestFunction interface {
    GenerateRequest() (*http.Request, error)
    GetMetadata() FunctionMetadata
}

type FunctionMetadata struct {
    Name        string
    Description string
    HTTPMethod  string
    ContentType string
}
```

**Responsibilities**:
- Parse and validate uploaded Go code
- Compile functions into executable plugins
- Load and execute request generation functions
- Handle function errors and timeouts

### 5. WebSocket Manager

**Purpose**: Manages real-time communication with web clients

**Key Interfaces**:
```go
type WebSocketManager interface {
    AddClient(conn *websocket.Conn) string
    RemoveClient(clientID string)
    BroadcastMetrics(metrics IntervalMetrics)
    BroadcastStatus(status TestStatus)
}
```

**Responsibilities**:
- Manage WebSocket client connections
- Broadcast real-time metrics updates
- Handle client disconnections gracefully
- Rate limit message broadcasting

## Data Models

### Test Configuration
```go
type TestConfig struct {
    Duration          time.Duration `json:"duration"`
    RequestsPerSecond int          `json:"requestsPerSecond"`
    RampUpSpeed       int          `json:"rampUpSpeed"`
    RampUpInterval    time.Duration `json:"rampUpInterval"`
    MetricInterval    time.Duration `json:"metricInterval"`
    TargetURL         string       `json:"targetURL"`
    CustomFunction    string       `json:"customFunction,omitempty"`
}
```

### Metrics Data
```go
type MetricsData struct {
    Timestamp       time.Time     `json:"timestamp"`
    RequestCount    int          `json:"requestCount"`
    SuccessRate     float64      `json:"successRate"`
    CurrentRPS      float64      `json:"currentRPS"`
    AvgResponseTime time.Duration `json:"avgResponseTime"`
    MinResponseTime time.Duration `json:"minResponseTime"`
    MaxResponseTime time.Duration `json:"maxResponseTime"`
    ErrorCount      int          `json:"errorCount"`
}
```

### Test Results
```go
type TestResults struct {
    TestID          string        `json:"testId"`
    Config          TestConfig    `json:"config"`
    StartTime       time.Time     `json:"startTime"`
    EndTime         time.Time     `json:"endTime"`
    TotalRequests   int          `json:"totalRequests"`
    SuccessfulReqs  int          `json:"successfulRequests"`
    FailedRequests  int          `json:"failedRequests"`
    OverallMetrics  OverallMetrics `json:"overallMetrics"`
    IntervalData    []MetricsData `json:"intervalData"`
}
```

## Error Handling

### Function Compilation Errors
- Syntax validation before compilation
- Compilation error reporting with line numbers
- Runtime error handling with graceful degradation
- Timeout handling for long-running functions

### Network Errors
- Connection timeout handling
- DNS resolution failures
- HTTP error status code tracking
- Network connectivity monitoring

### Resource Management
- Memory usage monitoring and limits
- Goroutine leak prevention
- File handle management for uploads
- WebSocket connection cleanup

### Error Response Format
```go
type ErrorResponse struct {
    Error   string `json:"error"`
    Code    int    `json:"code"`
    Details string `json:"details,omitempty"`
}
```

## Testing Strategy

### Unit Testing
- Test each component in isolation
- Mock external dependencies (HTTP clients, file system)
- Test error conditions and edge cases
- Validate metric calculations and aggregations

### Integration Testing
- Test complete request flow from UI to backend
- Validate WebSocket communication
- Test function compilation and execution
- Verify file upload and processing

### Load Testing
- Test the load tester itself under high concurrency
- Validate metric accuracy under load
- Test memory usage and garbage collection
- Verify WebSocket performance with multiple clients

### End-to-End Testing
- Test complete user workflows
- Validate chart rendering and data visualization
- Test with various custom function types
- Cross-browser compatibility testing

### Performance Testing
- Benchmark request generation rates
- Memory usage profiling
- CPU usage optimization
- WebSocket message throughput testing

## Security Considerations

### Code Execution Security
- Sandbox custom function execution
- Limit function execution time and resources
- Validate function signatures and imports
- Prevent access to sensitive system resources

### Web Security
- CSRF protection for API endpoints
- Input validation and sanitization
- File upload size and type restrictions
- Rate limiting for API requests

### Network Security
- HTTPS support for production deployment
- WebSocket connection authentication
- Request header validation
- Target URL validation and restrictions