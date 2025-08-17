#!/bin/bash

# Go Load Tester - Integration Test Runner
# This script runs all integration tests for the load tester application

set -e

echo "=== Go Load Tester Integration Test Suite ==="
echo

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed or not in PATH"
    exit 1
fi

# Navigate to project root
cd "$(dirname "$0")/.."

echo "Building application..."
go build -o bin/loadtester ./cmd/loadtester

echo "Running unit tests first..."
go test ./internal/... -v

echo
echo "Running integration tests..."

# Run integration tests with verbose output
echo "1. Running basic integration tests..."
go test ./test -run TestEndToEndLoadTestWorkflow -v

echo
echo "2. Running WebSocket integration tests..."
go test ./test -run TestWebSocketRealTimeUpdates -v

echo
echo "3. Running file upload and compilation tests..."
go test ./test -run TestFileUploadAndCompilation -v

echo
echo "4. Running error handling tests..."
go test ./test -run TestErrorHandlingWorkflow -v
go test ./test -run TestErrorRecoveryWorkflow -v

echo
echo "5. Running concurrent test handling..."
go test ./test -run TestConcurrentTests -v

echo
echo "6. Running complete application workflow..."
go test ./test -run TestCompleteApplicationWorkflow -v

echo
echo "7. Running performance tests..."
go test ./test -run TestLoadTesterPerformance -v

echo
echo "8. Running high volume tests (if not in short mode)..."
go test ./test -run TestHighVolumeDataHandling -v

echo
echo "9. Running stress tests (if not in short mode)..."
go test ./test -run TestLoadTesterStressTest -v

echo
echo "10. Running WebSocket performance tests..."
go test ./test -run TestWebSocketPerformance -v

echo
echo "11. Running memory usage tests..."
go test ./test -run TestLoadTesterMemoryUsage -v

echo
echo "12. Running concurrency tests..."
go test ./test -run TestLoadTesterConcurrency -v

echo
echo "=== Running all integration tests together ==="
go test ./test -v

echo
echo "=== Running benchmarks ==="
go test ./test -bench=. -benchmem

echo
echo "=== Integration Test Summary ==="
echo "All integration tests completed successfully!"
echo
echo "Test Coverage:"
echo "✓ End-to-end load test workflow"
echo "✓ WebSocket real-time communication"
echo "✓ File upload and function compilation"
echo "✓ Error handling and recovery"
echo "✓ Concurrent test management"
echo "✓ Performance under high load"
echo "✓ Memory usage validation"
echo "✓ Stress testing"
echo "✓ Complete application workflow"
echo
echo "The load tester application has been thoroughly tested and validated."