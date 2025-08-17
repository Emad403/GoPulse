package compiler

import (
	"fmt"
)

// ExampleUsage demonstrates how to use the function compiler and loader system
func ExampleUsage() {
	// Example source code for a custom request function
	sourceCode := `package main

import (
	"net/http"
	"strings"
	"golang-load-tester/internal"
)

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	req, err := http.NewRequest("POST", "http://example.com/api", strings.NewReader("test data"))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

func (tf *TestFunction) GetMetadata() internal.FunctionMetadata {
	return internal.FunctionMetadata{
		Name:        "ExampleFunction",
		Description: "Example request function for testing",
		HTTPMethod:  "POST",
		ContentType: "application/json",
	}
}`

	// Create a compiler instance
	compiler, err := NewCompiler("")
	if err != nil {
		fmt.Printf("Failed to create compiler: %v\n", err)
		return
	}

	// Validate the source code first
	if err := compiler.ValidateFunction(sourceCode); err != nil {
		fmt.Printf("Validation failed: %v\n", err)
		return
	}

	fmt.Println("Source code validation passed!")

	// Note: Actual compilation would require a proper Go environment
	// and would create a plugin file. This is just for demonstration.
	fmt.Println("Source code is ready for compilation")

	// Example of using the wrapper system
	// (This would normally use a compiled plugin)
	fmt.Println("Wrapper system provides:")
	fmt.Println("- Timeout handling for request generation")
	fmt.Println("- Panic recovery to prevent crashes")
	fmt.Println("- Error tracking and health monitoring")
	fmt.Println("- Retry logic for transient failures")
	fmt.Println("- Safe metadata extraction")

	// Cleanup example
	if err := compiler.CleanupBuildDir(); err != nil {
		fmt.Printf("Cleanup warning: %v\n", err)
	}
}
