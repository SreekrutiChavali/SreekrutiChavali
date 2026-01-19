// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona_test

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/daytona"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/options"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
)

// ExampleBase demonstrates building custom Docker images with the image builder.
func ExampleBase() {
	// Create a simple image from a base
	image := daytona.Base("python:3.12-slim").
		Run("apt-get update && apt-get install -y git").
		PipInstall([]string{"requests", "numpy"}, options.WithFindLinks("https://pypi.org/simple")).
		Env("MY_VAR", "my-value").
		Workdir("/app")

	_ = image
	fmt.Println("Image builder configured")
}

// ExampleDebianSlim demonstrates using the DebianSlim helper for creating Python images.
func ExampleDebianSlim() {
	pythonVersion := "3.11"
	image := daytona.DebianSlim(&pythonVersion).
		PipInstall([]string{"flask", "requests"}, options.WithFindLinks("https://pypi.org/simple")).
		Expose([]int{5000}).
		Workdir("/app")

	_ = image
	fmt.Println("DebianSlim image configured")
}

// ExampleImageBuilder_Run demonstrates running commands in the image build.
func ExampleDockerImage_Run() {
	image := daytona.Base("ubuntu:22.04").
		Run("apt-get update").
		Run("apt-get install -y curl wget git").
		Run("rm -rf /var/lib/apt/lists/*")

	_ = image
	fmt.Println("Image with run commands configured")
}

// ExampleImageBuilder_Env demonstrates setting environment variables.
func ExampleDockerImage_Env() {
	image := daytona.Base("python:3.12-slim").
		Env("APP_ENV", "production").
		Env("DEBUG", "false").
		Env("LOG_LEVEL", "info")

	_ = image
	fmt.Println("Image with environment variables configured")
}

// ExampleImageBuilder_Workdir demonstrates setting the working directory.
func ExampleDockerImage_Workdir() {
	image := daytona.Base("python:3.12-slim").
		Workdir("/app").
		Run("mkdir -p src tests").
		Workdir("/app/src")

	_ = image
	fmt.Println("Image with workdir configured")
}

// ExampleImageBuilder_Expose demonstrates exposing ports.
func ExampleDockerImage_Expose() {
	image := daytona.Base("python:3.12-slim").
		Expose([]int{8080, 8443, 9000}).
		Env("PORT", "8080")

	_ = image
	fmt.Println("Image with exposed ports configured")
}

// ExampleImageBuilder_PipInstall demonstrates installing Python packages.
func ExampleDockerImage_PipInstall() {
	image := daytona.Base("python:3.12-slim").
		PipInstall([]string{"flask", "requests", "pandas"}, options.WithFindLinks("https://pypi.org/simple")).
		PipInstall([]string{"pytest", "black"}, options.WithFindLinks("https://pypi.org/simple"))

	_ = image
	fmt.Println("Image with pip packages configured")
}

// ExampleImageBuilder_AddLocalFile demonstrates adding local files to an image.
func ExampleDockerImage_AddLocalFile() {
	// Create temporary test files
	tmpDir := "/tmp/daytona-example"
	_ = os.MkdirAll(tmpDir, 0755)
	defer os.RemoveAll(tmpDir)

	configPath := tmpDir + "/config.json"
	configContent := []byte(`{"app_name": "Example", "version": "1.0.0"}`)
	_ = os.WriteFile(configPath, configContent, 0644)

	scriptPath := tmpDir + "/app.py"
	scriptContent := []byte(`print("Hello from app!")`)
	_ = os.WriteFile(scriptPath, scriptContent, 0755)

	// Create image with local files
	image := daytona.Base("python:3.12-slim").
		AddLocalFile(configPath, "/app/config.json").
		AddLocalFile(scriptPath, "/app/app.py").
		Workdir("/app").
		Run("chmod +x /app/app.py")

	_ = image
	fmt.Println("Image with local files configured")
}

// ExampleImageBuilder_complete demonstrates a complete image build workflow.
func ExampleDockerImage_complete() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Build a complete custom image
	image := daytona.Base("python:3.12-slim-bookworm").
		Run("apt-get update && apt-get install -y git curl jq").
		PipInstall([]string{"flask", "requests", "gunicorn"}, options.WithFindLinks("https://pypi.org/simple")).
		Env("FLASK_APP", "app.py").
		Env("FLASK_ENV", "production").
		Expose([]int{5000}).
		Workdir("/app")

	params := types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Name: "complete-custom-sandbox",
		},
		Image: image,
		Resources: &types.Resources{
			CPU:    2,
			Memory: 2,
		},
	}

	logChan := make(chan string, 100)
	go func() {
		for logLine := range logChan {
			fmt.Printf("[BUILD] %s\n", logLine)
		}
	}()

	sandbox, err := client.Create(ctx, params, options.WithTimeout(180*time.Second), options.WithLogChannel(logChan))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}

	fmt.Printf("Created sandbox: %s\n", sandbox.Name)

	// Verify the environment
	result, err := sandbox.Process.ExecuteCommand(ctx, "python3 --version && pip list | head -10")
	if err != nil {
		fmt.Printf("Failed to verify: %v\n", err)
	} else {
		fmt.Printf("Environment:\n%s\n", result.Result)
	}

	// Clean up
	_ = sandbox.Delete(ctx)
}

// ExampleClient_Create_withCustomImage demonstrates creating a sandbox with a custom Dockerfile.
func ExampleClient_Create_withCustomImage() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Create a custom image with Python packages
	image := daytona.Base("python:3.12-slim-bookworm").
		PipInstall([]string{"numpy", "pandas", "matplotlib"}, options.WithFindLinks("https://pypi.org/simple")).
		Env("APP_ENV", "development").
		Workdir("/app")

	params := types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Name: "custom-python-sandbox",
		},
		Image: image,
		Resources: &types.Resources{
			CPU:    1,
			Memory: 1,
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(120*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}

	fmt.Printf("Created sandbox: %s\n", sandbox.Name)

	// Verify packages are installed
	result, err := sandbox.Process.ExecuteCommand(ctx, "python3 -c 'import numpy, pandas, matplotlib; print(\"All packages imported successfully!\")'")
	if err != nil {
		fmt.Printf("Failed to verify packages: %v\n", err)
	} else {
		fmt.Printf("Output: %s\n", result.Result)
	}

	// Clean up
	_ = sandbox.Delete(ctx)
}

// ExampleClient_Create_withDebianSlim demonstrates using the DebianSlim helper.
func ExampleClient_Create_withDebianSlim() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	pythonVersion := "3.11"
	image := daytona.DebianSlim(&pythonVersion).
		PipInstall([]string{"requests", "flask"}, options.WithFindLinks("https://pypi.org/simple")).
		Expose([]int{5000}).
		Env("FLASK_APP", "app.py").
		Workdir("/app")

	params := types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Name: "debian-slim-sandbox",
		},
		Image: image,
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(120*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}

	fmt.Printf("Created sandbox: %s\n", sandbox.Name)

	// Verify Python version
	result, err := sandbox.Process.ExecuteCommand(ctx, "python3 --version")
	if err != nil {
		fmt.Printf("Failed to get Python version: %v\n", err)
	} else {
		fmt.Printf("Python version: %s\n", result.Result)
	}

	// Clean up
	_ = sandbox.Delete(ctx)
}
