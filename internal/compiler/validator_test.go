package compiler

import (
	"testing"
)

func TestCodeValidator_ValidateSyntax(t *testing.T) {
	validator := NewCodeValidator()

	tests := []struct {
		name        string
		sourceCode  string
		expectError bool
	}{
		{
			name: "valid syntax",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}`,
			expectError: false,
		},
		{
			name: "invalid syntax - missing brace",
			sourceCode: `package main

import "net/http"

type TestFunction struct{

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}`,
			expectError: true,
		},
		{
			name: "invalid syntax - malformed function",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction GenerateRequest() (*http.Request, error) {
	return nil, nil
}`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateSyntax(tt.sourceCode)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestCodeValidator_ValidateImports(t *testing.T) {
	validator := NewCodeValidator()

	tests := []struct {
		name        string
		sourceCode  string
		expectError bool
	}{
		{
			name: "has required imports",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}`,
			expectError: false,
		},
		{
			name: "missing net/http import",
			sourceCode: `package main

import "fmt"

type TestFunction struct{}`,
			expectError: true,
		},
		{
			name: "has additional imports",
			sourceCode: `package main

import (
	"net/http"
	"fmt"
	"time"
)

type TestFunction struct{}`,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateImports(tt.sourceCode)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestCodeValidator_ValidateInterface(t *testing.T) {
	validator := NewCodeValidator()

	tests := []struct {
		name        string
		sourceCode  string
		expectError bool
	}{
		{
			name: "valid RequestFunction implementation",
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
			name: "missing GenerateRequest method",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GetMetadata() FunctionMetadata {
	return FunctionMetadata{}
}`,
			expectError: true,
		},
		{
			name: "missing GetMetadata method",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}`,
			expectError: true,
		},
		{
			name: "wrong GenerateRequest signature - has parameters",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest(param string) (*http.Request, error) {
	return nil, nil
}

func (tf *TestFunction) GetMetadata() FunctionMetadata {
	return FunctionMetadata{}
}`,
			expectError: true,
		},
		{
			name: "wrong GenerateRequest signature - wrong return type",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (string, error) {
	return "", nil
}

func (tf *TestFunction) GetMetadata() FunctionMetadata {
	return FunctionMetadata{}
}`,
			expectError: true,
		},
		{
			name: "wrong GetMetadata signature - wrong return type",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}

func (tf *TestFunction) GetMetadata() string {
	return ""
}`,
			expectError: true,
		},
		{
			name: "no struct found",
			sourceCode: `package main

import "net/http"

func GenerateRequest() (*http.Request, error) {
	return nil, nil
}`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateInterface(tt.sourceCode)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestCodeValidator_ValidateFunction(t *testing.T) {
	validator := NewCodeValidator()

	tests := []struct {
		name        string
		sourceCode  string
		expectError bool
	}{
		{
			name: "fully valid function",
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
			name: "invalid syntax",
			sourceCode: `package main

import "net/http"

type TestFunction struct{

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}`,
			expectError: true,
		},
		{
			name: "missing imports",
			sourceCode: `package main

type TestFunction struct{}

func (tf *TestFunction) GenerateRequest() (*http.Request, error) {
	return nil, nil
}

func (tf *TestFunction) GetMetadata() FunctionMetadata {
	return FunctionMetadata{}
}`,
			expectError: true,
		},
		{
			name: "missing interface methods",
			sourceCode: `package main

import "net/http"

type TestFunction struct{}

func (tf *TestFunction) SomeOtherMethod() {
}`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateFunction(tt.sourceCode)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
