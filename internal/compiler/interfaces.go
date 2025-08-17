package compiler

import (
	"golang-load-tester/internal"
)

// FunctionCompiler defines the interface for compiling and loading request functions
type FunctionCompiler interface {
	CompileFunction(sourceCode string) (internal.RequestFunction, error)
	ValidateFunction(sourceCode string) error
}

// Validator defines the interface for validating Go source code
type Validator interface {
	ValidateSyntax(sourceCode string) error
	ValidateInterface(sourceCode string) error
	ValidateImports(sourceCode string) error
}

// Loader defines the interface for loading compiled plugins
type Loader interface {
	LoadPlugin(pluginPath string) (internal.RequestFunction, error)
	UnloadPlugin(pluginPath string) error
}
