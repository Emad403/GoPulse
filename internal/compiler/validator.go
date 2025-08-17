package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// CodeValidator implements validation for Go source code
type CodeValidator struct {
	fileSet *token.FileSet
}

// NewCodeValidator creates a new code validator
func NewCodeValidator() *CodeValidator {
	return &CodeValidator{
		fileSet: token.NewFileSet(),
	}
}

// ValidateSyntax checks if the Go source code has valid syntax
func (v *CodeValidator) ValidateSyntax(sourceCode string) error {
	_, err := parser.ParseFile(v.fileSet, "function.go", sourceCode, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("syntax validation failed: %w", err)
	}
	return nil
}

// ValidateInterface checks if the code implements the RequestFunction interface
func (v *CodeValidator) ValidateInterface(sourceCode string) error {
	file, err := parser.ParseFile(v.fileSet, "function.go", sourceCode, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("failed to parse code: %w", err)
	}

	var hasGenerateRequest, hasGetMetadata bool
	var structName string

	// Find the struct that should implement RequestFunction
	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.TypeSpec:
			if _, ok := node.Type.(*ast.StructType); ok {
				structName = node.Name.Name
			}
		case *ast.FuncDecl:
			if node.Recv != nil && len(node.Recv.List) > 0 {
				// Check if this is a method on our struct
				if recv, ok := node.Recv.List[0].Type.(*ast.StarExpr); ok {
					if ident, ok := recv.X.(*ast.Ident); ok && ident.Name == structName {
						switch node.Name.Name {
						case "GenerateRequest":
							hasGenerateRequest = v.validateGenerateRequestSignature(node)
						case "GetMetadata":
							hasGetMetadata = v.validateGetMetadataSignature(node)
						}
					}
				}
			}
		}
		return true
	})

	if structName == "" {
		return fmt.Errorf("no struct type found in source code")
	}

	if !hasGenerateRequest {
		return fmt.Errorf("missing or invalid GenerateRequest() (*http.Request, error) method")
	}

	if !hasGetMetadata {
		return fmt.Errorf("missing or invalid GetMetadata() FunctionMetadata method")
	}

	return nil
}

// validateGenerateRequestSignature checks if GenerateRequest method has correct signature
func (v *CodeValidator) validateGenerateRequestSignature(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params != nil && len(funcDecl.Type.Params.List) > 0 {
		return false // Should have no parameters
	}

	if funcDecl.Type.Results == nil || len(funcDecl.Type.Results.List) != 2 {
		return false // Should return exactly 2 values
	}

	// Check first return type (*http.Request)
	firstResult := funcDecl.Type.Results.List[0]
	if starExpr, ok := firstResult.Type.(*ast.StarExpr); ok {
		if selectorExpr, ok := starExpr.X.(*ast.SelectorExpr); ok {
			if ident, ok := selectorExpr.X.(*ast.Ident); ok {
				if ident.Name == "http" && selectorExpr.Sel.Name == "Request" {
					// Check second return type (error)
					secondResult := funcDecl.Type.Results.List[1]
					if ident, ok := secondResult.Type.(*ast.Ident); ok && ident.Name == "error" {
						return true
					}
				}
			}
		}
	}

	return false
}

// validateGetMetadataSignature checks if GetMetadata method has correct signature
func (v *CodeValidator) validateGetMetadataSignature(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params != nil && len(funcDecl.Type.Params.List) > 0 {
		return false // Should have no parameters
	}

	if funcDecl.Type.Results == nil || len(funcDecl.Type.Results.List) != 1 {
		return false // Should return exactly 1 value
	}

	// Check return type (FunctionMetadata)
	result := funcDecl.Type.Results.List[0]
	if ident, ok := result.Type.(*ast.Ident); ok && ident.Name == "FunctionMetadata" {
		return true
	}

	return false
}

// ValidateImports checks if the code has required imports
func (v *CodeValidator) ValidateImports(sourceCode string) error {
	file, err := parser.ParseFile(v.fileSet, "function.go", sourceCode, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("failed to parse code: %w", err)
	}

	requiredImports := map[string]bool{
		"net/http": false,
	}

	// Check imports
	for _, imp := range file.Imports {
		importPath := strings.Trim(imp.Path.Value, `"`)
		if _, required := requiredImports[importPath]; required {
			requiredImports[importPath] = true
		}
	}

	// Check if all required imports are present
	var missingImports []string
	for importPath, found := range requiredImports {
		if !found {
			missingImports = append(missingImports, importPath)
		}
	}

	if len(missingImports) > 0 {
		return fmt.Errorf("missing required imports: %v", missingImports)
	}

	return nil
}

// ValidateFunction performs comprehensive validation of the Go source code
func (v *CodeValidator) ValidateFunction(sourceCode string) error {
	if err := v.ValidateSyntax(sourceCode); err != nil {
		return err
	}

	if err := v.ValidateImports(sourceCode); err != nil {
		return err
	}

	if err := v.ValidateInterface(sourceCode); err != nil {
		return err
	}

	return nil
}
