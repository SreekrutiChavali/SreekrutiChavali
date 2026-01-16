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

// ExampleCodeInterpreterService demonstrates using the code interpreter.
func ExampleCodeInterpreterService() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	params := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	interpreter := sandbox.CodeInterpreter

	// Simple code execution
	channels, err := interpreter.RunCode(
		ctx,
		"print('Hello from Daytona!')\nprint('Python version:', __import__('sys').version)",
	)
	if err != nil {
		fmt.Printf("Failed to run code: %v\n", err)
		return
	}

	result := <-channels.Done
	fmt.Printf("Output:\n%s\n", result.Stdout)
	if result.Stderr != "" {
		fmt.Printf("Stderr:\n%s\n", result.Stderr)
	}
	if result.Error != nil {
		fmt.Printf("Error: %s - %s\n", result.Error.Name, result.Error.Value)
	}
}

// ExampleCodeInterpreterService_streaming demonstrates code execution with real-time streaming.
func ExampleCodeInterpreterService_streaming() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	params := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	interpreter := sandbox.CodeInterpreter

	channels, err := interpreter.RunCode(
		ctx,
		`import time
for i in range(5):
    print(f"Processing step {i+1}...")
    time.sleep(0.5)
print("Done!")`,
	)
	if err != nil {
		fmt.Printf("Failed to run code: %v\n", err)
		return
	}

	// Start goroutines to read from channels in real-time
	go func() {
		for msg := range channels.Stdout {
			fmt.Printf("[STDOUT] %s", msg.Text)
		}
	}()
	go func() {
		for msg := range channels.Stderr {
			fmt.Printf("[STDERR] %s", msg.Text)
		}
	}()
	go func() {
		for execErr := range channels.Errors {
			fmt.Printf("[ERROR] %s: %s\n", execErr.Name, execErr.Value)
		}
	}()

	// Wait for execution to complete
	<-channels.Done
	fmt.Println("Execution completed")
}

// ExampleCodeInterpreterService_withEnv demonstrates code execution with environment variables.
func ExampleCodeInterpreterService_withEnv() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	params := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	interpreter := sandbox.CodeInterpreter

	env := map[string]string{
		"MY_VAR":    "Hello",
		"MY_NUMBER": "42",
	}
	channels, err := interpreter.RunCode(
		ctx,
		`import os
print(f"MY_VAR: {os.environ.get('MY_VAR')}")
print(f"MY_NUMBER: {os.environ.get('MY_NUMBER')}")`,
		options.WithEnv(env),
	)
	if err != nil {
		fmt.Printf("Failed to run code: %v\n", err)
		return
	}

	result := <-channels.Done
	fmt.Printf("Output:\n%s\n", result.Stdout)
}

// ExampleCodeInterpreterService_timeout demonstrates code execution with timeout.
func ExampleCodeInterpreterService_timeout() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	params := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	interpreter := sandbox.CodeInterpreter

	channels, err := interpreter.RunCode(
		ctx,
		`import time
print("Starting long operation...")
time.sleep(10)  # This will timeout after 2 seconds
print("This won't be printed")`,
		options.WithInterpreterTimeout(2*time.Second),
	)
	if err != nil {
		fmt.Printf("Failed to run code: %v\n", err)
		return
	}

	result := <-channels.Done
	if result.Error != nil {
		fmt.Printf("Expected timeout error: %s - %s\n", result.Error.Name, result.Error.Value)
	}
}

// ExampleCodeInterpreterService_dataProcessing demonstrates data processing with the interpreter.
func ExampleCodeInterpreterService_dataProcessing() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	params := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	interpreter := sandbox.CodeInterpreter

	channels, err := interpreter.RunCode(
		ctx,
		`import json

# Simulate data processing
data = [1, 2, 3, 4, 5]
squared = [x**2 for x in data]
print(f"Original: {data}")
print(f"Squared: {squared}")
print(f"Sum: {sum(squared)}")

# Output as JSON
result = {
    "original": data,
    "squared": squared,
    "sum": sum(squared)
}
print(json.dumps(result, indent=2))`,
	)
	if err != nil {
		fmt.Printf("Failed to run code: %v\n", err)
		return
	}

	result := <-channels.Done
	fmt.Printf("Output:\n%s\n", result.Stdout)
}

// ExampleCodeInterpreterService_CreateContext demonstrates using custom interpreter contexts.
func ExampleCodeInterpreterService_CreateContext() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	params := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	interpreter := sandbox.CodeInterpreter

	// Create a custom context with a specific working directory
	cwd := "/tmp"
	contextInfo, err := interpreter.CreateContext(ctx, &cwd)
	if err != nil {
		fmt.Printf("Failed to create context: %v\n", err)
		return
	}
	fmt.Printf("Created context: %v\n", contextInfo["id"])

	// Use the custom context
	contextID := contextInfo["id"].(string)
	channels, err := interpreter.RunCode(
		ctx,
		`import os
print(f"Current directory: {os.getcwd()}")
print(f"Files: {os.listdir('.')[:5]}")  # Show first 5 files`,
		options.WithCustomContext(contextID),
	)
	if err != nil {
		fmt.Printf("Failed to run code in custom context: %v\n", err)
		return
	}

	result := <-channels.Done
	fmt.Printf("Output:\n%s\n", result.Stdout)
}

// ExampleCodeInterpreterService_errorHandling demonstrates error handling with the interpreter.
func ExampleCodeInterpreterService_errorHandling() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	params := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Delete(ctx) }()

	interpreter := sandbox.CodeInterpreter

	channels, err := interpreter.RunCode(
		ctx,
		`# This will cause a runtime error
x = 1 / 0`,
	)
	if err != nil {
		fmt.Printf("Failed to run code: %v\n", err)
		return
	}

	// Read from error channel in real-time
	go func() {
		for execErr := range channels.Errors {
			fmt.Printf("Caught error: %s\n", execErr.Name)
			fmt.Printf("Message: %s\n", execErr.Value)
			if execErr.Traceback != nil {
				fmt.Printf("Traceback:\n%s\n", *execErr.Traceback)
			}
		}
	}()

	result := <-channels.Done
	if result.Error != nil {
		fmt.Printf("Execution completed with error: %s\n", result.Error.Name)
	}
}
