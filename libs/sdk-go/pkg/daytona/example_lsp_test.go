// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona_test

import (
	"context"
	"fmt"
	"time"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/daytona"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/options"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
)

// ExampleLspServerService demonstrates using the LSP server.
func ExampleLspServerService() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	sandbox, err := client.Create(ctx, &types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
		Image: "python:3.11",
		Resources: &types.Resources{
			CPU:    1,
			Memory: 1,
		},
	}, options.WithTimeout(120*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	// Create a Python file to work with
	pythonCode := `def greet(name):
    """Greet someone by name."""
    return f"Hello, {name}!"

def calculate_sum(a, b):
    """Calculate the sum of two numbers."""
    return a + b

# Main code
if __name__ == "__main__":
    print(greet("World"))
    print(calculate_sum(5, 3))
`

	workDir, err := sandbox.GetWorkingDir(ctx)
	if err != nil {
		fmt.Printf("Failed to get working directory: %v\n", err)
		return
	}

	if err := sandbox.FileSystem.UploadFile(ctx, []byte(pythonCode), workDir+"/main.py"); err != nil {
		fmt.Printf("Failed to create Python file: %v\n", err)
		return
	}

	// Create LSP server for Python
	lsp := daytona.NewLspServerService(sandbox.ToolboxClient, types.LspLanguagePython, workDir)

	// Start the LSP server
	if err := lsp.Start(ctx); err != nil {
		fmt.Printf("Failed to start LSP server: %v\n", err)
		return
	}
	defer func() { _ = lsp.Stop(ctx) }()

	// Notify LSP about the opened file
	if err := lsp.DidOpen(ctx, "main.py"); err != nil {
		fmt.Printf("Failed to notify LSP: %v\n", err)
		return
	}

	// Get document symbols
	symbols, err := lsp.DocumentSymbols(ctx, "main.py")
	if err != nil {
		fmt.Printf("Failed to get document symbols: %v\n", err)
		return
	}
	fmt.Printf("Found %d symbols in main.py\n", len(symbols))

	// Get completions at a specific position
	completions, err := lsp.Completions(ctx, "main.py", types.Position{Line: 10, Character: 10})
	if err != nil {
		fmt.Printf("Failed to get completions: %v\n", err)
		return
	}
	if completions != nil {
		fmt.Println("Code completions retrieved successfully!")
	}

	// Close the file
	if err := lsp.DidClose(ctx, "main.py"); err != nil {
		fmt.Printf("Failed to close file: %v\n", err)
		return
	}

	fmt.Println("LSP server demo completed successfully!")
}

// ExampleLspServerService_completions demonstrates getting code completions.
func ExampleLspServerService_completions() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	sandbox, err := client.Create(ctx, &types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
		Image: "python:3.11",
	}, options.WithTimeout(120*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	workDir, _ := sandbox.GetWorkingDir(ctx)

	// Create a Python file
	code := `import os

def main():
    os.  # Cursor here for completion
`
	_ = sandbox.FileSystem.UploadFile(ctx, []byte(code), workDir+"/test.py")

	// Create and start LSP
	lsp := daytona.NewLspServerService(sandbox.ToolboxClient, types.LspLanguagePython, workDir)
	_ = lsp.Start(ctx)
	defer func() { _ = lsp.Stop(ctx) }()

	// Open file
	_ = lsp.DidOpen(ctx, "test.py")

	// Get completions at position (line 4, after "os.")
	completions, err := lsp.Completions(ctx, "test.py", types.Position{Line: 4, Character: 7})
	if err != nil {
		fmt.Printf("Failed to get completions: %v\n", err)
		return
	}

	if completions != nil {
		fmt.Println("Code completions retrieved successfully!")
	}

	_ = lsp.DidClose(ctx, "test.py")
}

// ExampleLspServerService_documentSymbols demonstrates getting document symbols.
func ExampleLspServerService_documentSymbols() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	sandbox, err := client.Create(ctx, &types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
		Image: "python:3.11",
	}, options.WithTimeout(120*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	workDir, _ := sandbox.GetWorkingDir(ctx)

	// Create a Python file with multiple symbols
	code := `class Calculator:
    def __init__(self):
        self.result = 0

    def add(self, a, b):
        return a + b

    def subtract(self, a, b):
        return a - b

def helper_function():
    pass

CONSTANT_VALUE = 42
`
	_ = sandbox.FileSystem.UploadFile(ctx, []byte(code), workDir+"/calculator.py")

	// Create and start LSP
	lsp := daytona.NewLspServerService(sandbox.ToolboxClient, types.LspLanguagePython, workDir)
	_ = lsp.Start(ctx)
	defer func() { _ = lsp.Stop(ctx) }()

	// Open file and get symbols
	_ = lsp.DidOpen(ctx, "calculator.py")

	symbols, err := lsp.DocumentSymbols(ctx, "calculator.py")
	if err != nil {
		fmt.Printf("Failed to get symbols: %v\n", err)
		return
	}

	fmt.Printf("Found %d top-level symbols\n", len(symbols))

	_ = lsp.DidClose(ctx, "calculator.py")
}

// ExampleNewLspServerService demonstrates creating an LSP server service.
func ExampleNewLspServerService() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	sandbox, err := client.Create(ctx, &types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
		Image: "python:3.11",
	}, options.WithTimeout(120*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	workDir, _ := sandbox.GetWorkingDir(ctx)

	// Create LSP server for different languages
	pythonLsp := daytona.NewLspServerService(sandbox.ToolboxClient, types.LspLanguagePython, workDir)
	_ = pythonLsp

	// For TypeScript/JavaScript
	// typescriptLsp := daytona.NewLspServerService(sandbox.ToolboxClient, types.LspLanguageTypescript, workDir)

	fmt.Println("LSP server services created")
}
