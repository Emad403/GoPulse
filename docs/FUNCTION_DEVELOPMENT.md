# Custom Function Development Guide

This guide explains how to create custom request generation functions for the Go Load Tester.

## Overview

Custom functions allow you to generate dynamic, complex HTTP requests for realistic load testing scenarios. Each function is a Go program that implements a specific interface and gets compiled dynamically by the load tester.

## Function Interface

Every custom function must implement two required functions:

```go
func GenerateRequest() (*http.Request, error)
func GetMetadata() map[string]interface{}
```

### GenerateRequest()

This function is called for each HTTP request during the load test. It must return a properly configured `*http.Request` or an error.

**Signature:**
```go
func GenerateRequest() (*http.Request, error)
```

**Requirements:**
- Must return a valid `*http.Request`
- The request URL will be replaced with the target URL from test configuration
- Should handle errors gracefully
- Must be thread-safe (called concurrently)

### GetMetadata()

This function provides information about your custom function for display and debugging purposes.

**Signature:**
```go
func GetMetadata() map[string]interface{}
```

**Required fields:**
- `name`: Function identifier
- `description`: Human-readable description
- `method`: HTTP method (GET, POST, PUT, etc.)
- `contentType`: Content-Type header value

## Basic Function Template

```go
package main

import (
    "net/http"
)

func GenerateRequest() (*http.Request, error) {
    req, err := http.NewRequest("GET", "", nil)
    if err != nil {
        return nil, err
    }
    
    // Add headers, body, etc.
    req.Header.Set("User-Agent", "Go-Load-Tester/1.0")
    
    return req, nil
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "my_function",
        "description": "Description of what this function does",
        "method":      "GET",
        "contentType": "",
    }
}
```

## Function Examples

### 1. Simple GET Request

```go
package main

import (
    "net/http"
)

func GenerateRequest() (*http.Request, error) {
    req, err := http.NewRequest("GET", "", nil)
    if err != nil {
        return nil, err
    }
    
    req.Header.Set("Accept", "application/json")
    req.Header.Set("User-Agent", "LoadTester/1.0")
    
    return req, nil
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "simple_get",
        "description": "Simple GET request with headers",
        "method":      "GET",
        "contentType": "",
    }
}
```

### 2. Dynamic JSON POST

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "math/rand"
    "net/http"
    "time"
)

func GenerateRequest() (*http.Request, error) {
    // Create dynamic payload
    payload := map[string]interface{}{
        "timestamp": time.Now().Unix(),
        "userId":    rand.Intn(10000),
        "action":    "test_action",
        "data": map[string]interface{}{
            "value": rand.Float64() * 100,
            "id":    fmt.Sprintf("item_%d", rand.Intn(1000)),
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
    req.Header.Set("X-Request-ID", fmt.Sprintf("req_%d", time.Now().UnixNano()))
    
    return req, nil
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "dynamic_json",
        "description": "POST request with dynamic JSON payload",
        "method":      "POST",
        "contentType": "application/json",
    }
}
```

### 3. Form Data with File Upload

```go
package main

import (
    "bytes"
    "fmt"
    "mime/multipart"
    "net/http"
    "math/rand"
    "time"
)

func GenerateRequest() (*http.Request, error) {
    var buf bytes.Buffer
    writer := multipart.NewWriter(&buf)
    
    // Add form fields
    writer.WriteField("username", fmt.Sprintf("user_%d", rand.Intn(1000)))
    writer.WriteField("timestamp", fmt.Sprintf("%d", time.Now().Unix()))
    
    // Add file field
    fileWriter, err := writer.CreateFormFile("upload", "test.txt")
    if err != nil {
        return nil, err
    }
    
    fileContent := fmt.Sprintf("Test file content %d", rand.Intn(10000))
    fileWriter.Write([]byte(fileContent))
    
    writer.Close()
    
    req, err := http.NewRequest("POST", "", &buf)
    if err != nil {
        return nil, err
    }
    
    req.Header.Set("Content-Type", writer.FormDataContentType())
    
    return req, nil
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "form_upload",
        "description": "Multipart form with file upload",
        "method":      "POST",
        "contentType": "multipart/form-data",
    }
}
```

### 4. Authenticated Request

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

func GenerateRequest() (*http.Request, error) {
    payload := map[string]interface{}{
        "action": "authenticated_action",
        "timestamp": time.Now().Unix(),
    }
    
    jsonData, err := json.Marshal(payload)
    if err != nil {
        return nil, err
    }
    
    req, err := http.NewRequest("POST", "", bytes.NewBuffer(jsonData))
    if err != nil {
        return nil, err
    }
    
    // Add authentication
    req.Header.Set("Authorization", "Bearer " + generateToken())
    req.Header.Set("Content-Type", "application/json")
    
    return req, nil
}

func generateToken() string {
    // In real scenarios, implement proper token generation/retrieval
    return fmt.Sprintf("token_%d", time.Now().Unix())
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "auth_request",
        "description": "Authenticated API request",
        "method":      "POST",
        "contentType": "application/json",
    }
}
```

## Advanced Techniques

### 1. Request Correlation

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "sync/atomic"
    "time"
)

var requestCounter int64

func GenerateRequest() (*http.Request, error) {
    // Generate unique correlation ID
    correlationID := fmt.Sprintf("corr_%d_%d", 
        time.Now().Unix(), 
        atomic.AddInt64(&requestCounter, 1))
    
    payload := map[string]interface{}{
        "correlationId": correlationID,
        "timestamp":     time.Now().Unix(),
        "sequence":      atomic.LoadInt64(&requestCounter),
    }
    
    jsonData, _ := json.Marshal(payload)
    req, _ := http.NewRequest("POST", "", bytes.NewBuffer(jsonData))
    
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-Correlation-ID", correlationID)
    
    return req, nil
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "correlated_request",
        "description": "Request with correlation tracking",
        "method":      "POST",
        "contentType": "application/json",
    }
}
```

### 2. Weighted Random Data

```go
package main

import (
    "bytes"
    "encoding/json"
    "math/rand"
    "net/http"
)

func GenerateRequest() (*http.Request, error) {
    // Weighted selection of request types
    requestType := selectWeightedType()
    
    payload := map[string]interface{}{
        "type": requestType,
        "data": generateDataForType(requestType),
    }
    
    jsonData, _ := json.Marshal(payload)
    req, _ := http.NewRequest("POST", "", bytes.NewBuffer(jsonData))
    req.Header.Set("Content-Type", "application/json")
    
    return req, nil
}

func selectWeightedType() string {
    // 70% type A, 20% type B, 10% type C
    r := rand.Float64()
    if r < 0.7 {
        return "typeA"
    } else if r < 0.9 {
        return "typeB"
    }
    return "typeC"
}

func generateDataForType(requestType string) interface{} {
    switch requestType {
    case "typeA":
        return map[string]interface{}{"simple": true}
    case "typeB":
        return map[string]interface{}{"complex": []int{1, 2, 3}}
    case "typeC":
        return map[string]interface{}{"heavy": make([]int, 100)}
    default:
        return nil
    }
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "weighted_requests",
        "description": "Weighted random request generation",
        "method":      "POST",
        "contentType": "application/json",
    }
}
```

### 3. State Management

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "sync"
    "time"
)

var (
    sessionMutex sync.RWMutex
    sessions     = make(map[string]time.Time)
)

func GenerateRequest() (*http.Request, error) {
    sessionID := getOrCreateSession()
    
    payload := map[string]interface{}{
        "sessionId": sessionID,
        "timestamp": time.Now().Unix(),
        "action":    "session_action",
    }
    
    jsonData, _ := json.Marshal(payload)
    req, _ := http.NewRequest("POST", "", bytes.NewBuffer(jsonData))
    
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-Session-ID", sessionID)
    
    return req, nil
}

func getOrCreateSession() string {
    sessionMutex.Lock()
    defer sessionMutex.Unlock()
    
    // Clean up old sessions
    now := time.Now()
    for id, created := range sessions {
        if now.Sub(created) > 5*time.Minute {
            delete(sessions, id)
        }
    }
    
    // Create new session
    sessionID := fmt.Sprintf("sess_%d", now.UnixNano())
    sessions[sessionID] = now
    
    return sessionID
}

func GetMetadata() map[string]interface{} {
    return map[string]interface{}{
        "name":        "stateful_requests",
        "description": "Requests with session state management",
        "method":      "POST",
        "contentType": "application/json",
    }
}
```

## Best Practices

### 1. Performance Optimization

- **Minimize allocations**: Reuse objects when possible
- **Avoid blocking operations**: Don't make external calls in GenerateRequest()
- **Use efficient data structures**: Choose appropriate types for your data
- **Cache static data**: Don't regenerate constant values

```go
// ❌ Inefficient - creates new slice every time
func GenerateRequest() (*http.Request, error) {
    categories := []string{"A", "B", "C"} // Created every call
    category := categories[rand.Intn(len(categories))]
    // ...
}

// ✅ Efficient - reuse static data
var categories = []string{"A", "B", "C"}

func GenerateRequest() (*http.Request, error) {
    category := categories[rand.Intn(len(categories))]
    // ...
}
```

### 2. Error Handling

- **Handle all errors**: Don't ignore error returns
- **Provide meaningful errors**: Include context in error messages
- **Fail fast**: Return errors immediately when detected

```go
func GenerateRequest() (*http.Request, error) {
    data, err := json.Marshal(payload)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal payload: %w", err)
    }
    
    req, err := http.NewRequest("POST", "", bytes.NewBuffer(data))
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }
    
    return req, nil
}
```

### 3. Thread Safety

- **Use atomic operations**: For counters and simple state
- **Protect shared state**: Use mutexes for complex shared data
- **Avoid global mutable state**: When possible, keep state local

```go
// ✅ Thread-safe counter
var requestCounter int64

func GenerateRequest() (*http.Request, error) {
    id := atomic.AddInt64(&requestCounter, 1)
    // Use id in request
}
```

### 4. Resource Management

- **Limit resource usage**: Don't create unbounded data structures
- **Clean up resources**: Remove old data periodically
- **Monitor memory usage**: Be aware of memory consumption

## Testing Your Functions

### 1. Local Testing

Test your function locally before uploading:

```go
package main

import (
    "fmt"
    "testing"
)

func TestGenerateRequest(t *testing.T) {
    req, err := GenerateRequest()
    if err != nil {
        t.Fatalf("GenerateRequest failed: %v", err)
    }
    
    if req.Method != "POST" {
        t.Errorf("Expected POST method, got %s", req.Method)
    }
    
    if req.Header.Get("Content-Type") != "application/json" {
        t.Error("Missing or incorrect Content-Type header")
    }
}

func TestGetMetadata(t *testing.T) {
    metadata := GetMetadata()
    
    if metadata["name"] == nil {
        t.Error("Metadata missing name field")
    }
    
    if metadata["method"] == nil {
        t.Error("Metadata missing method field")
    }
}
```

### 2. Benchmark Testing

```go
func BenchmarkGenerateRequest(b *testing.B) {
    for i := 0; i < b.N; i++ {
        _, err := GenerateRequest()
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

## Common Pitfalls

### 1. URL Handling

❌ **Don't set the URL in your function:**
```go
// Wrong - URL will be overridden
req, _ := http.NewRequest("POST", "https://example.com/api", body)
```

✅ **Use empty string - it will be replaced:**
```go
// Correct - URL will be set by the load tester
req, _ := http.NewRequest("POST", "", body)
```

### 2. Package Restrictions

❌ **Avoid restricted packages:**
```go
import "os/exec"  // Not allowed
import "syscall"  // Not allowed
import "unsafe"   // Not allowed
```

✅ **Use allowed packages:**
```go
import "net/http"
import "encoding/json"
import "time"
import "math/rand"
```

### 3. Infinite Loops

❌ **Avoid blocking operations:**
```go
func GenerateRequest() (*http.Request, error) {
    for {
        // This will block the load tester
        time.Sleep(time.Second)
    }
}
```

### 4. Memory Leaks

❌ **Don't accumulate unbounded data:**
```go
var allRequests []RequestData // Grows forever

func GenerateRequest() (*http.Request, error) {
    data := RequestData{...}
    allRequests = append(allRequests, data) // Memory leak
    // ...
}
```

## Debugging Functions

### 1. Add Logging

```go
import "log"

func GenerateRequest() (*http.Request, error) {
    log.Printf("Generating request at %v", time.Now())
    // ... rest of function
}
```

### 2. Validate Inputs

```go
func GenerateRequest() (*http.Request, error) {
    payload := createPayload()
    
    // Validate payload before marshaling
    if err := validatePayload(payload); err != nil {
        return nil, fmt.Errorf("invalid payload: %w", err)
    }
    
    // ... continue with request creation
}
```

### 3. Test Incrementally

Start with a simple function and add complexity gradually:

1. Basic request creation
2. Add headers
3. Add body
4. Add dynamic data
5. Add error handling

## Function Deployment

### 1. File Requirements

- File must have `.go` extension
- Must be valid Go source code
- Must implement required interface
- Should be under 1MB in size

### 2. Upload Process

1. Save your function to a `.go` file
2. Use the web interface or API to upload
3. Check compilation results
4. Test with a small load test first

### 3. Version Management

- Include version information in metadata
- Use descriptive function names
- Document changes in comments
- Keep backup copies of working functions

## Example Use Cases

### E-commerce Testing

```go
// Simulate shopping cart operations
func GenerateRequest() (*http.Request, error) {
    actions := []string{"add_to_cart", "remove_from_cart", "checkout"}
    action := actions[rand.Intn(len(actions))]
    
    payload := map[string]interface{}{
        "action":    action,
        "productId": rand.Intn(1000),
        "quantity":  rand.Intn(5) + 1,
        "userId":    rand.Intn(10000),
    }
    
    // ... create request
}
```

### API Rate Limiting Testing

```go
// Test different API keys with different rate limits
func GenerateRequest() (*http.Request, error) {
    apiKeys := []string{"key1", "key2", "key3"}
    apiKey := apiKeys[rand.Intn(len(apiKeys))]
    
    req, _ := http.NewRequest("GET", "", nil)
    req.Header.Set("X-API-Key", apiKey)
    
    return req, nil
}
```

### Database Load Simulation

```go
// Simulate different database operations
func GenerateRequest() (*http.Request, error) {
    operations := map[string]interface{}{
        "read":   {"table": "users", "id": rand.Intn(10000)},
        "write":  {"table": "logs", "data": "log entry"},
        "update": {"table": "profiles", "id": rand.Intn(1000)},
    }
    
    opType := []string{"read", "write", "update"}[rand.Intn(3)]
    payload := operations[opType]
    
    // ... create request
}
```

This guide should help you create effective custom functions for your load testing needs. Start simple and gradually add complexity as you become more comfortable with the interface and requirements.