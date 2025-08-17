# Troubleshooting Guide

This guide helps you diagnose and resolve common issues with the Go Load Tester application.

## Common Issues

### 1. Test Won't Start

#### Symptoms
- "Start Test" button doesn't work
- Error message: "Test already running"
- HTTP 409 Conflict response

#### Possible Causes & Solutions

**Another test is already running:**
```bash
# Check test status
curl http://localhost:8080/api/test/status

# Stop current test
curl -X POST http://localhost:8080/api/test/stop
```

**Invalid configuration parameters:**
- Check that duration is in valid Go format (`30s`, `5m`, `1h`)
- Ensure RPS values are positive integers
- Verify target URL is accessible and properly formatted

**Target URL is unreachable:**
```bash
# Test target URL manually
curl -I https://your-target-url.com

# Check DNS resolution
nslookup your-target-url.com
```

### 2. Low Success Rate

#### Symptoms
- Success rate below expected levels
- Many failed requests in results
- High error count in metrics

#### Diagnostic Steps

**Check target server capacity:**
```bash
# Monitor target server resources
# Check server logs for errors
# Verify server can handle the load
```

**Network connectivity issues:**
```bash
# Test network latency
ping your-target-server.com

# Check for packet loss
traceroute your-target-server.com

# Test bandwidth
curl -w "@curl-format.txt" -o /dev/null -s "https://your-target-url.com"
```

**Rate limiting on target:**
- Check if target server has rate limiting
- Look for HTTP 429 responses
- Reduce RPS and test again

**Custom function errors:**
- Review custom function implementation
- Check function logs for errors
- Test function independently

#### Solutions

1. **Reduce load gradually:**
   ```json
   {
     "requestsPerSecond": 10,
     "rampUpSpeed": 2,
     "rampUpInterval": "10s"
   }
   ```

2. **Increase timeouts:**
   - Modify HTTP client timeout in custom functions
   - Allow more time for server responses

3. **Optimize custom functions:**
   - Remove unnecessary processing
   - Cache reusable data
   - Handle errors gracefully

### 3. WebSocket Connection Issues

#### Symptoms
- Real-time metrics not updating
- WebSocket connection errors in browser console
- No live charts updating

#### Diagnostic Steps

**Check WebSocket endpoint:**
```javascript
// Test WebSocket connection in browser console
const ws = new WebSocket('ws://localhost:8080/ws');
ws.onopen = () => console.log('Connected');
ws.onerror = (error) => console.log('Error:', error);
```

**Browser compatibility:**
- Ensure browser supports WebSockets
- Check for browser extensions blocking WebSockets
- Try different browser

**Network/Proxy issues:**
- Check if corporate firewall blocks WebSockets
- Test without proxy
- Verify port 8080 is accessible

#### Solutions

1. **Refresh browser connection:**
   - Reload the page
   - Clear browser cache
   - Disable browser extensions

2. **Check server logs:**
   ```bash
   # Run with debug logging
   ./bin/loadtester -debug
   ```

3. **Test with curl:**
   ```bash
   # Test HTTP endpoints work
   curl http://localhost:8080/api/test/status
   ```

### 4. Custom Function Compilation Errors

#### Symptoms
- Function upload fails
- Compilation error messages
- "Invalid function" errors

#### Common Function Issues

**Missing required methods:**
```go
// ❌ Incorrect - missing methods
func MyFunction() {
    // Missing GenerateRequest() and GetMetadata()
}

// ✅ Correct - implements required interface
func GenerateRequest() (*http.Request, error) {
    // Implementation
}

func GetMetadata() map[string]interface{} {
    // Implementation
}
```

**Invalid imports:**
```go
// ❌ Avoid restricted packages
import "os/exec"
import "syscall"

// ✅ Use allowed packages
import "net/http"
import "encoding/json"
```

**Syntax errors:**
```go
// ❌ Syntax error
func GenerateRequest() (*http.Request, error) {
    req, err := http.NewRequest("GET", "", nil
    // Missing closing parenthesis
}

// ✅ Correct syntax
func GenerateRequest() (*http.Request, error) {
    req, err := http.NewRequest("GET", "", nil)
    return req, err
}
```

#### Solutions

1. **Validate function locally:**
   ```bash
   # Test compilation locally
   go build your_function.go
   ```

2. **Use function templates:**
   - Start with provided examples
   - Modify incrementally
   - Test each change

3. **Check function size:**
   - Keep functions under 1MB
   - Remove unnecessary code
   - Optimize imports

### 5. High Memory Usage

#### Symptoms
- Application consuming excessive memory
- System becomes slow during tests
- Out of memory errors

#### Diagnostic Steps

**Monitor memory usage:**
```bash
# Check application memory
ps aux | grep loadtester

# Monitor system memory
free -h

# Use Go profiling
go tool pprof http://localhost:8080/debug/pprof/heap
```

#### Solutions

1. **Reduce test parameters:**
   ```json
   {
     "requestsPerSecond": 50,
     "metricInterval": "5s"
   }
   ```

2. **Optimize custom functions:**
   - Avoid memory leaks
   - Reuse objects when possible
   - Clean up resources

3. **Increase system resources:**
   - Add more RAM
   - Close other applications
   - Use dedicated test machine

### 6. Performance Issues

#### Symptoms
- Slow response times
- Lower than expected RPS
- Application becomes unresponsive

#### Diagnostic Steps

**Check system resources:**
```bash
# CPU usage
top -p $(pgrep loadtester)

# Network connections
netstat -an | grep :8080

# Disk I/O
iostat -x 1
```

**Profile the application:**
```bash
# CPU profiling
go tool pprof http://localhost:8080/debug/pprof/profile

# Goroutine profiling
go tool pprof http://localhost:8080/debug/pprof/goroutine
```

#### Solutions

1. **Optimize configuration:**
   - Reduce metric update frequency
   - Increase ramp-up intervals
   - Lower concurrent connections

2. **System optimization:**
   - Close unnecessary applications
   - Increase file descriptor limits
   - Use SSD storage

3. **Network optimization:**
   - Use wired connection
   - Reduce network latency
   - Increase bandwidth

## Error Messages Reference

### HTTP Errors

| Error | Cause | Solution |
|-------|-------|----------|
| 400 Bad Request | Invalid parameters | Check configuration format |
| 404 Not Found | Wrong endpoint | Verify URL path |
| 409 Conflict | Test already running | Stop current test first |
| 413 Payload Too Large | File too big | Reduce function size |
| 500 Internal Server Error | Server issue | Check server logs |

### WebSocket Errors

| Error | Cause | Solution |
|-------|-------|----------|
| Connection refused | Server not running | Start the application |
| Upgrade failed | Proxy blocking | Bypass proxy |
| Connection timeout | Network issue | Check connectivity |

### Compilation Errors

| Error | Cause | Solution |
|-------|-------|----------|
| Syntax error | Invalid Go code | Fix syntax |
| Missing method | Interface not implemented | Add required methods |
| Import error | Restricted package | Use allowed imports |

## Debug Mode

Enable debug logging for detailed troubleshooting:

```bash
# Start with debug logging
./bin/loadtester -debug

# Or set environment variable
DEBUG=true ./bin/loadtester
```

Debug mode provides:
- Detailed request/response logging
- Function compilation details
- WebSocket connection events
- Performance metrics

## Log Analysis

### Important Log Messages

**Successful test start:**
```
INFO: Load test started with config: {Duration:30s RPS:10 ...}
INFO: WebSocket client connected: client_123
```

**Function compilation:**
```
INFO: Compiling custom function: function_456
INFO: Function loaded successfully: my_custom_function
```

**Error conditions:**
```
ERROR: Failed to compile function: syntax error at line 15
WARN: High error rate detected: 25% failures
ERROR: Target server unreachable: connection timeout
```

### Log Locations

- **Console output**: Default logging destination
- **File logging**: Redirect with `./bin/loadtester > app.log 2>&1`
- **System logs**: Check `/var/log/` on Linux systems

## Performance Tuning

### System Limits

**Increase file descriptor limits:**
```bash
# Check current limits
ulimit -n

# Increase limits (temporary)
ulimit -n 65536

# Permanent increase (add to /etc/security/limits.conf)
* soft nofile 65536
* hard nofile 65536
```

**TCP tuning:**
```bash
# Increase TCP connection limits
echo 'net.core.somaxconn = 65536' >> /etc/sysctl.conf
echo 'net.ipv4.tcp_max_syn_backlog = 65536' >> /etc/sysctl.conf
sysctl -p
```

### Application Tuning

**Go runtime optimization:**
```bash
# Set garbage collection target
export GOGC=100

# Set maximum processors
export GOMAXPROCS=4
```

**Memory optimization:**
```bash
# Limit memory usage
export GOMEMLIMIT=2GiB
```

## Getting Help

### Collect Debug Information

Before seeking help, collect:

1. **Application version:**
   ```bash
   ./bin/loadtester -version
   ```

2. **System information:**
   ```bash
   uname -a
   go version
   ```

3. **Configuration used:**
   - Test parameters
   - Custom function code
   - System resources

4. **Error messages:**
   - Complete error text
   - Log files
   - Browser console errors

5. **Steps to reproduce:**
   - Exact sequence of actions
   - Expected vs actual behavior

### Support Channels

- **GitHub Issues**: Report bugs and feature requests
- **Documentation**: Check README and API docs
- **Community**: Discussion forums and chat
- **Professional Support**: Contact for enterprise support

### Self-Help Resources

1. **Run integration tests:**
   ```bash
   ./test/run_tests.sh
   ```

2. **Check examples:**
   - Review example configurations
   - Study sample functions
   - Follow tutorials

3. **Monitor resources:**
   - Use system monitoring tools
   - Profile application performance
   - Analyze network traffic

Remember: Most issues are configuration-related. Double-check your parameters and target server capacity before diving into complex debugging.