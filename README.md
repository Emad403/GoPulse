# Go Load Tester

A powerful, web-based load testing application built in Go that provides real-time metrics, customizable request functions, and comprehensive performance analysis.

## Features

- **Web-based Interface**: Clean, responsive UI for configuring and monitoring load tests
- **Real-time Metrics**: Live updates via WebSocket showing response times, success rates, and RPS
- **Custom Request Functions**: Upload Go functions to generate dynamic, complex request payloads
- **Visual Charts**: Interactive charts for response time trends, RPS, and success rates
- **Flexible Configuration**: Configurable duration, RPS, ramp-up parameters, and metrics intervals
- **Comprehensive Results**: Detailed test results with statistics and performance metrics

## Quick Start

### Prerequisites

- Go 1.19 or later
- Modern web browser

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd golang-load-tester
```

2. Install dependencies:
```bash
go mod download
```

3. Build the application:
```bash
go build -o bin/loadtester ./cmd/loadtester
```

4. Run the application:
```bash
./bin/loadtester
```

5. Open your browser and navigate to `http://localhost:8080`

### Basic Usage

1. **Configure Test Parameters**:
   - Duration: How long the test should run
   - Requests per Second: Target RPS for the test
   - Ramp-up Speed: How quickly to reach target RPS
   - Target URL: The endpoint to test

2. **Start the Test**: Click "Start Test" to begin load testing

3. **Monitor Real-time**: Watch live metrics and charts update during test execution

4. **Review Results**: Analyze comprehensive results when the test completes

## Configuration Options

### Test Parameters

| Parameter | Description | Example |
|-----------|-------------|---------|
| Duration | Test duration | `30s`, `5m`, `1h` |
| Requests per Second | Target RPS | `10`, `100`, `1000` |
| Ramp-up Speed | RPS increase per interval | `5`, `20`, `50` |
| Ramp-up Interval | Time between RPS increases | `1s`, `5s`, `10s` |
| Metric Interval | Frequency of metric updates | `1s`, `2s`, `5s` |
| Target URL | Endpoint to test | `https://api.example.com/endpoint` |

### Example Configuration

```json
{
  "duration": "2m",
  "requestsPerSecond": 50,
  "rampUpSpeed": 10,
  "rampUpInterval": "5s",
  "metricInterval": "2s",
  "targetURL": "https://httpbin.org/get"
}
```

## Custom Request Functions

Create dynamic request payloads by uploading Go functions that implement the required interface.

### Function Interface

Your custom function must implement:

```go
func GenerateRequest() (*http.Request, error) {
    // Create and return an HTTP request
}

func GetMetadata() map[string]interface{} {
    // Return function metadata
}
```

### Example Custom Function

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "time"
    "math/rand"
)

func GenerateRequest() (*http.Request, error) {
    // Create dynamic payload
    payload := map[string]interface{}{
        "timestamp": time.Now().Unix(),
        "userId":    rand.Intn(10000),
        "action":    "test_action",
        "data": map[string]interface{}{
            "randomValue": rand.Float64(),
            "testId":      "load_test_" + fmt.Sprintf("%d", rand.Intn(1000)),
        },
    }

    jsonData, err := json.Marshal(payload)
    if err != nil {
        return nil, err
    }

    req, err := http.NewRequest("POST", "", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, err
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-Test-Client", "go-load-tester")
    
    return req, nil
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "dynamic_json_function",
        "description": "Generates dynamic JSON payloads with random data",
        "method":      "POST",
        "contentType": "application/json",
    }
}
```

## API Documentation

### REST Endpoints

#### Start Test
```
POST /api/test/start
Content-Type: application/json

{
  "duration": "30s",
  "requestsPerSecond": 10,
  "rampUpSpeed": 2,
  "rampUpInterval": "5s",
  "metricInterval": "1s",
  "targetURL": "https://httpbin.org/get"
}
```

#### Stop Test
```
POST /api/test/stop
```

#### Get Test Status
```
GET /api/test/status

Response:
{
  "isRunning": true,
  "startTime": "2024-01-15T10:30:00Z",
  "elapsedTime": "15s",
  "progress": 0.5
}
```

#### Get Test Results
```
GET /api/test/results

Response:
{
  "testId": "test_123",
  "totalRequests": 150,
  "successfulRequests": 148,
  "failedRequests": 2,
  "overallMetrics": {
    "successRate": 98.67,
    "avgResponseTime": "125ms",
    "minResponseTime": "45ms",
    "maxResponseTime": "890ms"
  }
}
```

#### Upload Custom Function
```
POST /api/upload/function
Content-Type: multipart/form-data

Form field: function (file)
```

### WebSocket Events

Connect to `/ws` for real-time updates:

#### Metrics Update
```json
{
  "type": "metrics",
  "data": {
    "timestamp": "2024-01-15T10:30:15Z",
    "requestCount": 25,
    "successRate": 96.0,
    "currentRPS": 12.5,
    "avgResponseTime": "120ms"
  }
}
```

#### Status Update
```json
{
  "type": "status",
  "data": {
    "isRunning": true,
    "elapsedTime": "15s",
    "progress": 0.25
  }
}
```

## Architecture

The application follows a modular architecture:

- **Web Server**: Gin-based HTTP server serving API and static files
- **Load Test Engine**: Goroutine-based request generation with rate limiting
- **Metrics Collector**: Thread-safe metrics aggregation and statistics
- **WebSocket Manager**: Real-time communication with web clients
- **Function Compiler**: Dynamic compilation and loading of custom request functions

## Development

### Running Tests

```bash
# Run unit tests
go test ./internal/... -v

# Run integration tests
./test/run_tests.sh

# Run specific test
go test ./test -run TestEndToEndLoadTestWorkflow -v

# Run benchmarks
go test ./test -bench=. -benchmem
```

### Project Structure

```
├── cmd/loadtester/          # Application entry point
├── internal/                # Internal packages
│   ├── compiler/           # Function compilation
│   ├── engine/             # Load test engine
│   ├── errors/             # Error handling
│   ├── functions/          # Built-in functions
│   ├── http/               # HTTP client
│   ├── metrics/            # Metrics collection
│   ├── models/             # Data models
│   ├── server/             # Web server
│   └── websocket/          # WebSocket management
├── test/                   # Integration tests
├── web/                    # Web frontend
│   ├── static/             # CSS, JS, assets
│   └── templates/          # HTML templates
└── bin/                    # Built binaries
```

### Building for Production

```bash
# Build optimized binary
go build -ldflags="-s -w" -o bin/loadtester ./cmd/loadtester

# Cross-compile for different platforms
GOOS=linux GOARCH=amd64 go build -o bin/loadtester-linux ./cmd/loadtester
GOOS=windows GOARCH=amd64 go build -o bin/loadtester.exe ./cmd/loadtester
GOOS=darwin GOARCH=amd64 go build -o bin/loadtester-mac ./cmd/loadtester
```

## Performance Considerations

### Recommended Limits

- **Maximum RPS**: 10,000 (depends on target server and network)
- **Maximum Duration**: 24 hours
- **Maximum Concurrent Tests**: 1 (by design)
- **WebSocket Connections**: 100 concurrent clients

### Optimization Tips

1. **Target Server**: Ensure your target can handle the intended load
2. **Network**: Use adequate network bandwidth for high RPS tests
3. **Resources**: Monitor CPU and memory usage during high-load tests
4. **Custom Functions**: Keep request generation functions lightweight

## Troubleshooting

### Common Issues

#### Test Won't Start
- Check that target URL is accessible
- Verify no other test is currently running
- Ensure valid configuration parameters

#### Low Success Rate
- Check target server capacity and health
- Verify network connectivity
- Review custom function implementation
- Check for rate limiting on target server

#### WebSocket Connection Issues
- Verify browser WebSocket support
- Check for proxy/firewall blocking WebSocket connections
- Ensure server is running and accessible

#### Custom Function Compilation Errors
- Verify function implements required interface
- Check Go syntax and imports
- Ensure function doesn't use restricted packages
- Review function metadata format

### Debug Mode

Run with debug logging:
```bash
./bin/loadtester -debug
```

### Log Files

Application logs are written to stdout. Redirect to file if needed:
```bash
./bin/loadtester > loadtester.log 2>&1
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite
6. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For issues, questions, or contributions:
- Create an issue in the repository
- Review existing documentation
- Check the troubleshooting guide
- Run the integration test suite to verify functionality