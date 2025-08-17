package compiler

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang-load-tester/internal"
)

// Compiler implements the FunctionCompiler interface
type Compiler struct {
	validator    *CodeValidator
	buildDir     string
	pluginLoader *PluginLoader
}

// NewCompiler creates a new function compiler
func NewCompiler(buildDir string) (*Compiler, error) {
	if buildDir == "" {
		buildDir = filepath.Join(os.TempDir(), "loadtester-plugins")
	}

	// Create build directory if it doesn't exist
	if err := os.MkdirAll(buildDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create build directory: %w", err)
	}

	return &Compiler{
		validator:    NewCodeValidator(),
		buildDir:     buildDir,
		pluginLoader: NewPluginLoader(),
	}, nil
}

// CompileFunction compiles Go source code into a plugin and returns a RequestFunction
func (c *Compiler) CompileFunction(sourceCode string) (internal.RequestFunction, error) {
	// First validate the source code
	if err := c.validator.ValidateFunction(sourceCode); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Generate unique plugin name based on timestamp
	pluginName := fmt.Sprintf("func_%d", time.Now().UnixNano())
	pluginDir := filepath.Join(c.buildDir, pluginName)

	// Create plugin directory
	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create plugin directory: %w", err)
	}

	// Write source code to file
	sourceFile := filepath.Join(pluginDir, "main.go")
	if err := c.writeSourceFile(sourceFile, sourceCode); err != nil {
		return nil, fmt.Errorf("failed to write source file: %w", err)
	}

	// Create go.mod file for the plugin
	if err := c.createGoMod(pluginDir, pluginName); err != nil {
		return nil, fmt.Errorf("failed to create go.mod: %w", err)
	}

	// Compile the plugin
	pluginPath := filepath.Join(pluginDir, pluginName+".so")
	if err := c.compilePlugin(pluginDir, sourceFile, pluginPath); err != nil {
		return nil, fmt.Errorf("compilation failed: %w", err)
	}

	// Load the plugin
	requestFunc, err := c.pluginLoader.LoadPlugin(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load plugin: %w", err)
	}

	return requestFunc, nil
}

// ValidateFunction validates Go source code without compiling
func (c *Compiler) ValidateFunction(sourceCode string) error {
	return c.validator.ValidateFunction(sourceCode)
}

// writeSourceFile writes the source code to a file with necessary imports and package declaration
func (c *Compiler) writeSourceFile(filePath, sourceCode string) error {
	// Prepare the complete source code with necessary imports
	completeSource := c.prepareSourceCode(sourceCode)

	return ioutil.WriteFile(filePath, []byte(completeSource), 0644)
}

// prepareSourceCode adds necessary imports and ensures proper package structure
func (c *Compiler) prepareSourceCode(sourceCode string) string {
	// Check if source already has package main
	if !strings.Contains(sourceCode, "package main") {
		sourceCode = strings.Replace(sourceCode, "package main", "", 1)
		sourceCode = "package main\n\n" + sourceCode
	}

	// Add necessary imports if not present
	requiredImports := []string{
		`"golang-load-tester/internal"`,
	}

	for _, imp := range requiredImports {
		if !strings.Contains(sourceCode, imp) {
			// Find import block or create one
			if strings.Contains(sourceCode, "import (") {
				sourceCode = strings.Replace(sourceCode, "import (", "import (\n\t"+imp, 1)
			} else if strings.Contains(sourceCode, `import "`) {
				// Convert single import to import block
				importLine := ""
				lines := strings.Split(sourceCode, "\n")
				for i, line := range lines {
					if strings.Contains(line, `import "`) {
						importLine = strings.TrimSpace(line)
						lines[i] = "import (\n\t" + strings.TrimPrefix(importLine, "import ") + "\n\t" + imp + "\n)"
						break
					}
				}
				sourceCode = strings.Join(lines, "\n")
			} else {
				// Add import block after package declaration
				lines := strings.Split(sourceCode, "\n")
				for i, line := range lines {
					if strings.HasPrefix(line, "package ") {
						newLines := make([]string, 0, len(lines)+3)
						newLines = append(newLines, lines[:i+1]...)
						newLines = append(newLines, "", "import (", "\t"+imp, ")")
						newLines = append(newLines, lines[i+1:]...)
						sourceCode = strings.Join(newLines, "\n")
						break
					}
				}
			}
		}
	}

	// Add plugin export function
	exportFunc := `
// NewRequestFunction creates and returns a new instance of the request function
func NewRequestFunction() internal.RequestFunction {
	return &TestFunction{}
}
`

	if !strings.Contains(sourceCode, "NewRequestFunction") {
		sourceCode += exportFunc
	}

	return sourceCode
}

// createGoMod creates a go.mod file for the plugin
func (c *Compiler) createGoMod(pluginDir, pluginName string) error {
	goModContent := fmt.Sprintf(`module %s

go 1.24

require golang-load-tester v0.0.0

replace golang-load-tester => ../../..
`, pluginName)

	goModPath := filepath.Join(pluginDir, "go.mod")
	return ioutil.WriteFile(goModPath, []byte(goModContent), 0644)
}

// compilePlugin compiles the Go source into a plugin
func (c *Compiler) compilePlugin(pluginDir, sourceFile, outputPath string) error {
	cmd := exec.Command("go", "build", "-buildmode=plugin", "-o", outputPath, sourceFile)
	cmd.Dir = pluginDir

	// Set environment variables
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compilation error: %w\nOutput: %s", err, string(output))
	}

	return nil
}

// CleanupBuildDir removes old plugin files to prevent disk space issues
func (c *Compiler) CleanupBuildDir() error {
	entries, err := ioutil.ReadDir(c.buildDir)
	if err != nil {
		return err
	}

	cutoff := time.Now().Add(-24 * time.Hour) // Remove files older than 24 hours

	for _, entry := range entries {
		if entry.IsDir() && entry.ModTime().Before(cutoff) {
			pluginPath := filepath.Join(c.buildDir, entry.Name())
			if err := os.RemoveAll(pluginPath); err != nil {
				// Log error but continue cleanup
				continue
			}
		}
	}

	return nil
}
