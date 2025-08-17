package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewCompiler(t *testing.T) {
	tempDir := filepath.Join(os.TempDir(), "test-compiler")
	defer os.RemoveAll(tempDir)

	compiler, err := NewCompiler(tempDir)
	if err != nil {
		t.Fatalf("failed to create compiler: %v", err)
	}

	if compiler.buildDir != tempDir {
		t.Errorf("expected build dir %s, got %s", tempDir, compiler.buildDir)
	}

	// Check if directory was created
	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		t.Errorf("build directory was not created")
	}
}

func TestCompiler_prepareSourceCode(t *testing.T) {
	compiler, _ := NewCompiler("")

	tests := []struct {
		name       string
		input      string
		shouldHave []string
	}{
		{
			name: "basic function",
			input: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}

func (tf *TestFunction) GetMetadata() FunctionMetadata {
	return FunctionMetadata{}
}`,
			shouldHave: []string{
				"package main",
				`"golang-load-tester/internal"`,
				"NewRequestFunction",
				"return &TestFunction{}",
			},
		},
		{
			name: "function without package main",
			input: `import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}`,
			shouldHave: []string{
				"package main",
				`"golang-load-tester/internal"`,
				"NewRequestFunction",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := compiler.prepareSourceCode(tt.input)

			for _, expected := range tt.shouldHave {
				if !strings.Contains(result, expected) {
					t.Errorf("prepared source code missing: %s", expected)
				}
			}
		})
	}
}

func TestCompiler_ValidateFunction(t *testing.T) {
	compiler, _ := NewCompiler("")

	tests := []struct {
		name        string
		sourceCode  string
		expectError bool
	}{
		{
			name: "valid function",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}

func (tf *TestFunction) GetMetadata() FunctionMetadata {
	return FunctionMetadata{}
}`,
			expectError: false,
		},
		{
			name: "invalid function - missing method",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := compiler.ValidateFunction(tt.sourceCode)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestCompiler_CleanupBuildDir(t *testing.T) {
	tempDir := filepath.Join(os.TempDir(), "test-cleanup")
	defer os.RemoveAll(tempDir)

	compiler, err := NewCompiler(tempDir)
	if err != nil {
		t.Fatalf("failed to create compiler: %v", err)
	}

	// Create some old directories
	oldDir := filepath.Join(tempDir, "old-plugin")
	if err := os.MkdirAll(oldDir, 0755); err != nil {
		t.Fatalf("failed to create old directory: %v", err)
	}

	// Set modification time to 25 hours ago
	oldTime := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(oldDir, oldTime, oldTime); err != nil {
		t.Fatalf("failed to set old time: %v", err)
	}

	// Create a new directory
	newDir := filepath.Join(tempDir, "new-plugin")
	if err := os.MkdirAll(newDir, 0755); err != nil {
		t.Fatalf("failed to create new directory: %v", err)
	}

	// Run cleanup
	if err := compiler.CleanupBuildDir(); err != nil {
		t.Errorf("cleanup failed: %v", err)
	}

	// Check that old directory was removed
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Errorf("old directory was not removed")
	}

	// Check that new directory still exists
	if _, err := os.Stat(newDir); os.IsNotExist(err) {
		t.Errorf("new directory was incorrectly removed")
	}
}
