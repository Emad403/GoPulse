package functions

import (
	"fmt"
	"time"

	"golang-load-tester/internal"
)

// ExampleIntegration demonstrates how to use the default and protobuf example functions
// with the load testing system
func ExampleIntegration() {
	fmt.Println("=== Load Tester Function Integration Examples ===")

	// Example 1: Using Default GET Function
	fmt.Println("\n1. Default GET Function Example:")
	defaultGET := NewDefaultHTTPFunction("http://httpbin.org/get", "GET")

	req, err := defaultGET.GenerateRequest()
	if err != nil {
		fmt.Printf("Error generating GET request: %v\n", err)
	} else {
		fmt.Printf("   Method: %s\n", req.Method)
		fmt.Printf("   URL: %s\n", req.URL.String())
		fmt.Printf("   Headers: %v\n", req.Header)
	}

	metadata := defaultGET.GetMetadata()
	fmt.Printf("   Metadata: %+v\n", metadata)

	// Example 2: Using Default POST Function
	fmt.Println("\n2. Default POST Function Example:")
	defaultPOST := NewDefaultHTTPFunction("http://httpbin.org/post", "POST")

	req, err = defaultPOST.GenerateRequest()
	if err != nil {
		fmt.Printf("Error generating POST request: %v\n", err)
	} else {
		fmt.Printf("   Method: %s\n", req.Method)
		fmt.Printf("   URL: %s\n", req.URL.String())
		fmt.Printf("   Content-Type: %s\n", req.Header.Get("Content-Type"))
		fmt.Printf("   Body present: %t\n", req.Body != nil)
	}

	metadata = defaultPOST.GetMetadata()
	fmt.Printf("   Metadata: %+v\n", metadata)

	// Example 3: Using Protobuf Example Function
	fmt.Println("\n3. Protobuf Example Function:")
	protobufFunc := NewProtobufExampleFunction("http://api.example.com/media/process")

	req, err = protobufFunc.GenerateRequest()
	if err != nil {
		fmt.Printf("Error generating protobuf request: %v\n", err)
	} else {
		fmt.Printf("   Method: %s\n", req.Method)
		fmt.Printf("   URL: %s\n", req.URL.String())
		fmt.Printf("   Content-Type: %s\n", req.Header.Get("Content-Type"))
		fmt.Printf("   X-Protobuf-Example: %s\n", req.Header.Get("X-Protobuf-Example"))
		fmt.Printf("   Body present: %t\n", req.Body != nil)
	}

	metadata = protobufFunc.GetMetadata()
	fmt.Printf("   Metadata: %+v\n", metadata)

	// Example 4: Test Configuration Integration
	fmt.Println("\n4. Integration with TestConfig:")

	config := internal.TestConfig{
		Duration:          30 * time.Second,
		RequestsPerSecond: 10,
		RampUpSpeed:       2,
		RampUpInterval:    5 * time.Second,
		MetricInterval:    1 * time.Second,
		TargetURL:         "http://api.example.com/test",
		CustomFunction:    "protobuf_example",
	}

	fmt.Printf("   Test Config: %+v\n", config)
	fmt.Printf("   Compatible with RequestFunction interface: ✓\n")

	// Example 5: Demonstrate randomization
	fmt.Println("\n5. Randomization Demonstration:")
	fmt.Println("   Generating 3 different requests to show randomization:")

	for i := 1; i <= 3; i++ {
		req, err := protobufFunc.GenerateRequest()
		if err != nil {
			fmt.Printf("   Request %d: Error - %v\n", i, err)
			continue
		}

		fmt.Printf("   Request %d: %s %s (Content-Length: %d)\n",
			i, req.Method, req.URL.String(), req.ContentLength)
	}

	fmt.Println("\n=== Integration Examples Complete ===")
}

// GetAvailableFunctions returns a list of available request functions
func GetAvailableFunctions() map[string]func(string) internal.RequestFunction {
	return map[string]func(string) internal.RequestFunction{
		"default_get": func(url string) internal.RequestFunction {
			return NewDefaultHTTPFunction(url, "GET")
		},
		"default_post": func(url string) internal.RequestFunction {
			return NewDefaultHTTPFunction(url, "POST")
		},
		"protobuf_example": func(url string) internal.RequestFunction {
			return NewProtobufExampleFunction(url)
		},
	}
}

// CreateRequestFunction creates a request function by name
func CreateRequestFunction(name, targetURL string) (internal.RequestFunction, error) {
	functions := GetAvailableFunctions()

	creator, exists := functions[name]
	if !exists {
		return nil, fmt.Errorf("unknown function type: %s", name)
	}

	return creator(targetURL), nil
}
