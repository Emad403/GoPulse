# Go Load Tester Examples

This directory contains example configurations and custom functions to help you get started with the Go Load Tester.

## Directory Structure

```
examples/
├── configs/           # Example test configurations
├── functions/         # Sample custom request functions
└── README.md         # This file
```

## Configuration Examples

### Basic Test (`configs/basic_test.json`)

A simple 30-second test perfect for getting started:

- **Duration**: 30 seconds
- **Target RPS**: 10 requests per second
- **Ramp-up**: Gradual increase from 2 to 10 RPS
- **Target**: httpbin.org (safe for testing)

**Use case**: First-time users, API validation, basic functionality testing

### High Load Test (`configs/high_load_test.json`)

Intensive testing configuration for performance validation:

- **Duration**: 5 minutes
- **Target RPS**: 500 requests per second
- **Ramp-up**: Aggressive scaling to full load
- **Target**: Your production-ready endpoint

**Use case**: Stress testing, capacity planning, performance benchmarking

**⚠️ Warning**: Only use against systems designed to handle high load

### Gradual Ramp (`configs/gradual_ramp.json`)

Slow, methodical load increase to find breaking points:

- **Duration**: 10 minutes
- **Target RPS**: 200 requests per second
- **Ramp-up**: Very gradual (5 RPS every 30 seconds)
- **Target**: API under capacity analysis

**Use case**: Finding performance limits, bottleneck identification, SLA validation

### Spike Test (`configs/spike_test.json`)

Rapid load increase to test sudden traffic spikes:

- **Duration**: 2 minutes
- **Target RPS**: 300 requests per second
- **Ramp-up**: Fast scaling (100 RPS every 5 seconds)
- **Target**: Auto-scaling enabled systems

**Use case**: Auto-scaling validation, circuit breaker testing, peak traffic simulation

## Function Examples

### Simple GET (`functions/simple_get.go`)

Basic GET request with custom headers:

```go
func GenerateRequest() (*http.Request, error) {
    req, err := http.NewRequest("GET", "", nil)
    req.Header.Set("User-Agent", "Go-Load-Tester/1.0")
    req.Header.Set("Accept", "application/json")
    return req, err
}
```

**Features**:
- Clean, minimal implementation
- Custom headers
- Perfect starting point for new functions

### Dynamic JSON (`functions/dynamic_json.go`)

POST requests with randomized JSON payloads:

```go
payload := map[string]interface{}{
    "timestamp": time.Now().Unix(),
    "userId":    rand.Intn(10000),
    "data": map[string]interface{}{
        "randomValue": rand.Float64() * 100,
        "category":    selectRandomCategory(),
    },
}
```

**Features**:
- Dynamic data generation
- Realistic user simulation
- Nested JSON structures
- Random value generation

### Form Data (`functions/form_data.go`)

Multipart form data with file uploads:

```go
writer := multipart.NewWriter(&buf)
writer.WriteField("username", fmt.Sprintf("testuser_%d", rand.Intn(1000)))
fileWriter, _ := writer.CreateFormFile("upload", "test_file.txt")
```

**Features**:
- File upload simulation
- Form field handling
- Multipart encoding
- Dynamic file content

### Authentication (`functions/auth_bearer.go`)

Bearer token authenticated requests:

```go
token := generateMockToken()
req.Header.Set("Authorization", "Bearer "+token)
req.Header.Set("X-API-Version", "v1")
```

**Features**:
- Bearer token authentication
- API versioning headers
- Client identification
- Mock JWT generation

### XML/SOAP (`functions/xml_soap.go`)

SOAP envelope generation for legacy services:

```go
soapEnvelope := generateSOAPEnvelope()
req.Header.Set("Content-Type", "text/xml; charset=utf-8")
req.Header.Set("SOAPAction", "\"http://example.com/TestService/TestOperation\"")
```

**Features**:
- SOAP envelope creation
- XML payload generation
- Legacy service support
- Dynamic SOAP parameters

## Quick Start Guide

### 1. Run a Basic Test

```bash
# Start the load tester
./bin/loadtester

# Open browser to http://localhost:8080

# Use the basic_test.json configuration:
# - Duration: 30s
# - RPS: 10
# - Target: https://httpbin.org/get
```

### 2. Upload a Custom Function

```bash
# Upload the dynamic JSON function
curl -X POST http://localhost:8080/api/upload/function \
  -F "function=@examples/functions/dynamic_json.go"

# Start a test using the uploaded function
```

### 3. Monitor Results

- Watch real-time metrics in the web interface
- Observe charts updating during test execution
- Review comprehensive results when complete

## Configuration Tips

### Choosing RPS Values

| Scenario | Recommended RPS | Notes |
|----------|----------------|-------|
| Development API | 1-10 | Safe for local testing |
| Staging Environment | 10-100 | Validate before production |
| Production Load Test | 100-1000+ | Monitor target system |
| Stress Testing | 1000+ | Ensure adequate resources |

### Ramp-up Strategies

**Gradual Ramp-up** (Recommended for most cases):
- Start low, increase slowly
- Allows system to adapt
- Easier to identify breaking points

**Aggressive Ramp-up** (For spike testing):
- Fast increase to target load
- Tests auto-scaling and resilience
- May overwhelm unprepared systems

**Step Ramp-up** (For capacity planning):
- Increase in discrete steps
- Hold at each level to observe behavior
- Good for finding exact capacity limits

### Target Selection

**Safe Targets for Testing**:
- `https://httpbin.org/get` - HTTP testing service
- `https://httpbin.org/post` - For POST request testing
- `https://jsonplaceholder.typicode.com/posts` - JSON API testing

**Production Targets**:
- Always get permission before load testing
- Start with low RPS and increase gradually
- Monitor target system resources
- Have rollback plan ready

## Function Development Workflow

### 1. Start Simple

Begin with the `simple_get.go` example:
- Copy the basic structure
- Modify headers as needed
- Test locally before uploading

### 2. Add Complexity Gradually

Progress through examples:
1. Simple GET → Basic POST
2. Static data → Dynamic data
3. Simple headers → Authentication
4. JSON → Other formats (XML, form data)

### 3. Test and Iterate

```bash
# Test function compilation locally
go build your_function.go

# Upload and test with low RPS
# Monitor for errors and performance
# Iterate based on results
```

## Common Use Cases

### API Performance Testing

**Configuration**: `basic_test.json` or `gradual_ramp.json`
**Function**: `dynamic_json.go`
**Goal**: Validate API response times and throughput

### Authentication System Testing

**Configuration**: `spike_test.json`
**Function**: `auth_bearer.go`
**Goal**: Test authentication under load, token validation performance

### File Upload Testing

**Configuration**: `high_load_test.json` (with lower RPS)
**Function**: `form_data.go`
**Goal**: Test file upload endpoints, storage system performance

### Legacy System Testing

**Configuration**: `gradual_ramp.json`
**Function**: `xml_soap.go`
**Goal**: Test SOAP services, XML processing capabilities

### E-commerce Load Testing

**Configuration**: Custom configuration with realistic user patterns
**Function**: Modified `dynamic_json.go` with shopping cart operations
**Goal**: Simulate realistic user behavior, test checkout processes

## Best Practices

### Configuration Best Practices

1. **Start Small**: Begin with low RPS and short duration
2. **Monitor Resources**: Watch CPU, memory, and network on target system
3. **Gradual Increase**: Increase load incrementally to find limits
4. **Document Results**: Keep records of configurations and results

### Function Best Practices

1. **Keep It Simple**: Start with basic functions and add complexity gradually
2. **Handle Errors**: Always check and handle error conditions
3. **Be Efficient**: Minimize memory allocations and processing time
4. **Test Locally**: Validate functions before uploading

### Safety Guidelines

1. **Get Permission**: Always get approval before testing production systems
2. **Start Low**: Begin with minimal load and increase carefully
3. **Monitor Impact**: Watch target system health during tests
4. **Have Rollback**: Be prepared to stop tests if issues arise
5. **Off-Peak Testing**: Run major tests during low-traffic periods

## Troubleshooting

### Common Issues

**Function Won't Compile**:
- Check Go syntax
- Verify required methods are implemented
- Review import statements

**Low Success Rate**:
- Reduce RPS
- Check target system capacity
- Verify network connectivity

**WebSocket Not Working**:
- Refresh browser
- Check for proxy/firewall issues
- Verify server is running

### Getting Help

1. **Check Documentation**: Review README and API docs
2. **Run Tests**: Use the integration test suite
3. **Start Simple**: Use provided examples as starting points
4. **Monitor Logs**: Check application logs for error details

## Contributing Examples

We welcome contributions of new examples! Please:

1. Follow existing naming conventions
2. Include comprehensive comments
3. Test thoroughly before submitting
4. Update this README with new examples

### Example Submission Checklist

- [ ] Function compiles without errors
- [ ] Includes proper metadata
- [ ] Has meaningful variable names
- [ ] Includes error handling
- [ ] Tested with actual load test
- [ ] Documentation updated

## License

These examples are provided under the same license as the main project. Feel free to use, modify, and distribute as needed for your load testing requirements.