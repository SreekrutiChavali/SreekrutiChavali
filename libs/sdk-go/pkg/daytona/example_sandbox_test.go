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

// ExampleSandbox_lifecycle demonstrates sandbox lifecycle operations.
func ExampleSandbox_lifecycle() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Create a sandbox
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
	fmt.Printf("Sandbox created: %s (State: %s)\n", sandbox.Name, sandbox.State)

	// Set labels on the sandbox
	labels := map[string]string{
		"public": "true",
		"env":    "development",
	}
	if err := sandbox.SetLabels(ctx, labels); err != nil {
		fmt.Printf("Failed to set labels: %v\n", err)
		return
	}
	fmt.Println("Labels set successfully")

	// Stop the sandbox
	if err := sandbox.Stop(ctx); err != nil {
		fmt.Printf("Failed to stop sandbox: %v\n", err)
		return
	}
	fmt.Println("Sandbox stopped")

	// Refresh sandbox state
	sandbox, err = client.Get(ctx, sandbox.ID)
	if err != nil {
		fmt.Printf("Failed to get sandbox: %v\n", err)
		return
	}
	fmt.Printf("Sandbox state after stop: %s\n", sandbox.State)

	// Start the sandbox
	if err := sandbox.Start(ctx); err != nil {
		fmt.Printf("Failed to start sandbox: %v\n", err)
		return
	}
	fmt.Println("Sandbox started")

	// Execute a command
	result, err := sandbox.Process.ExecuteCommand(ctx, "echo \"Hello World!\"")
	if err != nil {
		fmt.Printf("Failed to execute command: %v\n", err)
		return
	}
	fmt.Printf("Command output: %s\n", result.Result)

	// Delete the sandbox
	if err := sandbox.Delete(ctx); err != nil {
		fmt.Printf("Failed to delete sandbox: %v\n", err)
	}
	fmt.Println("Sandbox deleted")
}

// ExampleSandbox_SetAutoDeleteInterval demonstrates auto-delete interval settings.
func ExampleSandbox_SetAutoDeleteInterval() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Create sandbox with default auto-delete (disabled)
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
	fmt.Printf("Default auto-delete interval: %d (disabled)\n", sandbox.AutoDeleteInterval)

	// Set auto-delete to 60 minutes after stop
	interval := 60
	if err := sandbox.SetAutoDeleteInterval(ctx, &interval); err != nil {
		fmt.Printf("Failed to set auto-delete interval: %v\n", err)
		return
	}

	// Refresh sandbox info
	sandbox, _ = client.Get(ctx, sandbox.ID)
	fmt.Printf("Updated auto-delete interval: %d minutes\n", sandbox.AutoDeleteInterval)

	// Delete immediately upon stopping (0 minutes)
	immediateInterval := 0
	if err := sandbox.SetAutoDeleteInterval(ctx, &immediateInterval); err != nil {
		fmt.Printf("Failed to set auto-delete interval: %v\n", err)
		return
	}
	fmt.Println("Auto-delete set to immediate")

	// Disable auto-delete (-1)
	disableInterval := -1
	if err := sandbox.SetAutoDeleteInterval(ctx, &disableInterval); err != nil {
		fmt.Printf("Failed to set auto-delete interval: %v\n", err)
		return
	}
	fmt.Println("Auto-delete disabled")

	// Clean up
	_ = sandbox.Delete(ctx)
}

// ExampleSandbox_SetAutoArchiveInterval demonstrates auto-archive interval settings.
func ExampleSandbox_SetAutoArchiveInterval() {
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
	fmt.Printf("Default auto-archive interval: %d minutes\n", sandbox.AutoArchiveInterval)

	// Set interval to 1 hour
	interval := 60
	if err := sandbox.SetAutoArchiveInterval(ctx, &interval); err != nil {
		fmt.Printf("Failed to set auto-archive interval: %v\n", err)
		return
	}

	// Refresh sandbox info
	sandbox, _ = client.Get(ctx, sandbox.ID)
	fmt.Printf("Updated auto-archive interval: %d minutes\n", sandbox.AutoArchiveInterval)

	// Clean up
	_ = sandbox.Delete(ctx)
}

// ExampleSandbox_networkSettings demonstrates network settings configuration.
func ExampleSandbox_networkSettings() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Example 1: Default network settings
	params1 := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
		},
	}

	sandbox1, err := client.Create(ctx, params1, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	fmt.Printf("Network Block All: %v\n", sandbox1.NetworkBlockAll)
	_ = sandbox1.Delete(ctx)

	// Example 2: Block all network access
	blockAll := true
	params2 := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language:        types.CodeLanguagePython,
			NetworkBlockAll: blockAll,
		},
	}

	sandbox2, err := client.Create(ctx, params2, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	fmt.Printf("Network Block All (blocked): %v\n", sandbox2.NetworkBlockAll)
	_ = sandbox2.Delete(ctx)

	// Example 3: Allow list of network addresses
	allowList := "192.168.1.0/16,10.0.0.0/24"
	params3 := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language:         types.CodeLanguagePython,
			NetworkAllowList: &allowList,
		},
	}

	sandbox3, err := client.Create(ctx, params3, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}
	if sandbox3.NetworkAllowList != nil {
		fmt.Printf("Network Allow List: %s\n", *sandbox3.NetworkAllowList)
	}
	_ = sandbox3.Delete(ctx)
}

// ExampleSandbox_GetUserHomeDir demonstrates getting sandbox directories.
func ExampleSandbox_GetUserHomeDir() {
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

	// Get sandbox info
	homeDir, err := sandbox.GetUserHomeDir(ctx)
	if err != nil {
		fmt.Printf("Failed to get home directory: %v\n", err)
		return
	}
	fmt.Printf("Home directory: %s\n", homeDir)

	workDir, err := sandbox.GetWorkingDir(ctx)
	if err != nil {
		fmt.Printf("Failed to get working directory: %v\n", err)
		return
	}
	fmt.Printf("Working directory: %s\n", workDir)
}
