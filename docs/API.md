# Go Load Tester API Documentation

This document describes the REST API endpoints and WebSocket interface for the Go Load Tester application.

## Base URL

When running locally: `http://localhost:8080`

## Authentication

Currently, the API does not require authentication. In production environments, consider adding appropriate authentication mechanisms.

## REST API Endpoints

### Test Management

#### Start Load Test

Starts a new load test with the specified configuration.

**Endpoint:** `POST /api/test/start`

**Content-Type:** `application/json`

**Request Body:**
```json
{
  "duration": "30s",
  "requestsPerSecond": 10,
  "rampUpSpeed": 2,
  "rampUpInterval": "5s",
  "metricInterval": "2s",
  "targetURL": "https://httpbin.org/get"
}
```

**Request Parameters:**

| Field | Type | Required | Description | Example |
|-------|------|----------|-------------|---------|
| duration | string | Yes | Test duration (Go duration format) | "30s", "5m", "1h" |
| requestsPerSecond | integer | Yes | Target requests per second | 10, 100, 1000 |
| rampUpSpeed | integer | Yes | RPS increase per ramp interval | 5, 10, 20 |
| rampUpInterval | string | Yes | Time between RPS increases | "1s", "5s", "10s" |
| metricInterval | string | Yes | Frequency of metric updates | "1s", "2s", "5s" |
| targetURL | string | Yes | URL to test | "https://api.example.com/endpoint" |

**Success Response:**
```json
{
  "status": "success",
  "message": "Load test started successfully",
  "testId": "test_1642234567"
}
```

**Error Responses:**

*400 Bad Request:*
```json
{
  "error": "Invalid configuration",
  "details": "Duration must be positive"
}
```

*409 Conflict:*
```json
{
  "error": "Test already running",
  "details": "Stop the current test before starting a new one"
}
```

#### Stop Load Test

Stops the currently running load test.

**Endpoint:** `POST /api/test/stop`

**Success Response:**
```json
{
  "status": "success",
  "message": "Load test stopped successfully"
}
```

**Error Response:**

*400 Bad Request:*
```json
{
  "error": "No test running",
  "details": "There is no active test to stop"
}
```

#### Get Test Status

Returns the current status of the load test.

**Endpoint:** `GET /api/test/status`

**Success Response:**
```json
{
  "isRunning": true,
  "startTime": "2024-01-15T10:30:00Z",
  "elapsedTime": "15s",
  "progress": 0.5,
  "currentRPS": 8.5,
  "targetRPS": 10,
  "totalRequests": 127
}
```

**Response Fields:**

| Field | Type | Description |
|-------|------|-------------|
| isRunning | boolean | Whether a test is currently running |
| startTime | string | ISO 8601 timestamp of test start |
| elapsedTime | string | Duration since test started |
| progress | number | Test progress (0.0 to 1.0) |
| currentRPS | number | Current requests per second |
| targetRPS | number | Target requests per second |
| totalRequests | integer | Total requests sent so far |

#### Get Test Results

Returns comprehensive results for the last completed test.

**Endpoint:** `GET /api/test/results`

**Success Response:**
```json
{
  "testId": "test_1642234567",
  "config": {
    "duration": "30s",
    "requestsPerSecond": 10,
    "rampUpSpeed": 2,
    "rampUpInterval": "5s",
    "metricInterval": "2s",
    "targetURL": "https://httpbin.org/get"
  },
  "startTime": "2024-01-15T10:30:00Z",
  "endTime": "2024-01-15T10:30:30Z",
  "totalRequests": 150,
  "successfulRequests": 148,
  "failedRequests": 2,
  "overallMetrics": {
    "successRate": 98.67,
    "avgResponseTime": "125ms",
    "minResponseTime": "45ms",
    "maxResponseTime": "890ms",
    "p50ResponseTime": "120ms",
    "p95ResponseTime": "250ms",
    "p99ResponseTime": "450ms"
  },
  "intervalData": [
    {
      "timestamp": "2024-01-15T10:30:02Z",
      "requestCount": 10,
      "successRate": 100.0,
      "currentRPS": 5.0,
      "avgResponseTime": "110ms"
    }
  ]
}
```

### Function Management

#### Upload Custom Function

Uploads a custom Go function for request generation.

**Endpoint:** `POST /api/upload/function`

**Content-Type:** `multipart/form-data`

**Form Fields:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| function | file | Yes | Go source code file (.go) |

**Success Response:**
```json
{
  "status": "success",
  "message": "Function compiled and loaded successfully",
  "functionName": "custom_function_1642234567",
  "metadata": {
    "name": "my_custom_function",
    "description": "Custom request generator",
    "method": "POST",
    "contentType": "application/json"
  }
}
```

**Error Responses:**

*400 Bad Request:*
```json
{
  "error": "Invalid function",
  "details": "Function must implement GenerateRequest() method"
}
```

*413 Payload Too Large:*
```json
{
  "error": "File too large",
  "details": "Function file must be less than 1MB"
}
```

#### List Available Functions

Returns a list of available request generation functions.

**Endpoint:** `GET /api/functions`

**Success Response:**
```json
{
  "functions": [
    {
      "name": "default_get",
      "description": "Default GET request function",
      "method": "GET",
      "contentType": ""
    },
    {
      "name": "default_post",
      "description": "Default POST request function",
      "method": "POST",
      "contentType": "application/json"
    },
    {
      "name": "custom_function_1642234567",
      "description": "User uploaded function",
      "method": "POST",
      "contentType": "application/json"
    }
  ]
}
```

## WebSocket Interface

### Connection

Connect to the WebSocket endpoint for real-time updates:

**Endpoint:** `ws://localhost:8080/ws`

### Message Types

#### Metrics Update

Sent periodically during test execution with current metrics.

```json
{
  "type": "metrics",
  "timestamp": "2024-01-15T10:30:15Z",
  "data": {
    "requestCount": 25,
    "successRate": 96.0,
    "currentRPS": 12.5,
    "avgResponseTime": "120ms",
    "minResponseTime": "45ms",
    "maxResponseTime": "350ms",
    "errorCount": 1
  }
}
```

#### Status Update

Sent when test status changes.

```json
{
  "type": "status",
  "timestamp": "2024-01-15T10:30:15Z",
  "data": {
    "isRunning": true,
    "elapsedTime": "15s",
    "progress": 0.25,
    "currentRPS": 8.5,
    "targetRPS": 10
  }
}
```

#### Test Complete

Sent when a test completes.

```json
{
  "type": "complete",
  "timestamp": "2024-01-15T10:30:30Z",
  "data": {
    "testId": "test_1642234567",
    "totalRequests": 150,
    "successRate": 98.67,
    "avgResponseTime": "125ms"
  }
}
```

#### Error Message

Sent when an error occurs during test execution.

```json
{
  "type": "error",
  "timestamp": "2024-01-15T10:30:15Z",
  "data": {
    "error": "Target server unreachable",
    "details": "Connection timeout after 30s"
  }
}
```

#### Ping/Pong

Heartbeat messages to maintain connection.

```json
{
  "type": "ping",
  "timestamp": "2024-01-15T10:30:15Z"
}
```

Client should respond with:
```json
{
  "type": "pong",
  "timestamp": "2024-01-15T10:30:15Z"
}
```

## Error Handling

### HTTP Status Codes

| Code | Description |
|------|-------------|
| 200 | Success |
| 400 | Bad Request - Invalid parameters |
| 404 | Not Found - Endpoint doesn't exist |
| 409 | Conflict - Test already running |
| 413 | Payload Too Large - File too big |
| 500 | Internal Server Error |

### Error Response Format

All error responses follow this format:

```json
{
  "error": "Brief error description",
  "details": "Detailed error message",
  "code": "ERROR_CODE",
  "timestamp": "2024-01-15T10:30:15Z"
}
```

## Rate Limiting

The API implements basic rate limiting:

- **Test operations**: 1 request per second
- **Status checks**: 10 requests per second
- **Function uploads**: 1 request per minute
- **WebSocket connections**: 100 concurrent connections

## Examples

### Starting a Basic Test

```bash
curl -X POST http://localhost:8080/api/test/start \
  -H "Content-Type: application/json" \
  -d '{
    "duration": "30s",
    "requestsPerSecond": 10,
    "rampUpSpeed": 2,
    "rampUpInterval": "5s",
    "metricInterval": "2s",
    "targetURL": "https://httpbin.org/get"
  }'
```

### Uploading a Custom Function

```bash
curl -X POST http://localhost:8080/api/upload/function \
  -F "function=@my_function.go"
```

### WebSocket Connection (JavaScript)

```javascript
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onmessage = function(event) {
  const message = JSON.parse(event.data);
  
  switch(message.type) {
    case 'metrics':
      updateMetricsDisplay(message.data);
      break;
    case 'status':
      updateStatusDisplay(message.data);
      break;
    case 'complete':
      handleTestComplete(message.data);
      break;
    case 'error':
      handleError(message.data);
      break;
    case 'ping':
      ws.send(JSON.stringify({type: 'pong', timestamp: new Date().toISOString()}));
      break;
  }
};
```

## SDK Examples

### Go Client

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type TestConfig struct {
    Duration          string `json:"duration"`
    RequestsPerSecond int    `json:"requestsPerSecond"`
    RampUpSpeed       int    `json:"rampUpSpeed"`
    RampUpInterval    string `json:"rampUpInterval"`
    MetricInterval    string `json:"metricInterval"`
    TargetURL         string `json:"targetURL"`
}

func startTest(config TestConfig) error {
    jsonData, _ := json.Marshal(config)
    resp, err := http.Post("http://localhost:8080/api/test/start", 
        "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    return nil
}
```

### Python Client

```python
import requests
import json

def start_test(config):
    response = requests.post(
        'http://localhost:8080/api/test/start',
        headers={'Content-Type': 'application/json'},
        data=json.dumps(config)
    )
    return response.json()

config = {
    "duration": "30s",
    "requestsPerSecond": 10,
    "rampUpSpeed": 2,
    "rampUpInterval": "5s",
    "metricInterval": "2s",
    "targetURL": "https://httpbin.org/get"
}

result = start_test(config)
print(result)
```