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

// ExampleNewClient demonstrates creating a new Daytona client using environment variables.
func ExampleNewClient() {
	// Create a new Daytona client using environment variables
	// Set DAYTONA_API_KEY before running
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	_ = client
	fmt.Println("Client created successfully")
}

// ExampleNewClientWithConfig demonstrates creating a client with explicit configuration.
func ExampleNewClientWithConfig() {
	config := &types.DaytonaConfig{
		APIKey: "your-api-key",
		APIUrl: "https://app.daytona.io/api",
		Target: "us",
	}

	client, err := daytona.NewClientWithConfig(config)
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	_ = client
	fmt.Println("Client created with config")
}

// ExampleClient_List demonstrates listing sandboxes with pagination.
func ExampleClient_List() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Paginate through sandboxes with labels
	labels := map[string]string{
		"my-label": "my-value",
	}
	page := 1
	limit := 10

	sandboxList, err := client.List(ctx, labels, &page, &limit)
	if err != nil {
		fmt.Printf("Failed to list sandboxes: %v\n", err)
		return
	}

	fmt.Printf("Total sandboxes: %d\n", sandboxList.Total)
	fmt.Printf("Page: %d, Limit: %d\n", page, limit)
	for _, sandbox := range sandboxList.Items {
		fmt.Printf("  - %s: %s\n", sandbox.ID, sandbox.State)
	}
}

// ExampleClient_Get demonstrates getting a specific sandbox by ID.
func ExampleClient_Get() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	sandbox, err := client.Get(ctx, "sandbox-id-or-name")
	if err != nil {
		fmt.Printf("Failed to get sandbox: %v\n", err)
		return
	}

	fmt.Printf("Sandbox: %s (State: %s)\n", sandbox.Name, sandbox.State)
}

// ExampleClient_Create_withSnapshot demonstrates creating a sandbox from a snapshot.
func ExampleClient_Create_withSnapshot() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Create a sandbox with Python
	params := types.SnapshotParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Language: types.CodeLanguagePython,
			EnvVars: map[string]string{
				"EXAMPLE_VAR": "example_value",
			},
		},
	}

	sandbox, err := client.Create(ctx, params, options.WithTimeout(90*time.Second))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}

	fmt.Printf("Created sandbox: %s (ID: %s)\n", sandbox.Name, sandbox.ID)

	// Clean up
	if err := sandbox.Delete(ctx); err != nil {
		fmt.Printf("Failed to delete sandbox: %v\n", err)
	}
}

// ExampleClient_Create_withImage demonstrates creating a sandbox from a base image.
func ExampleClient_Create_withImage() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	params := types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Name: "simple-image-sandbox",
			EnvVars: map[string]string{
				"ENV": "production",
			},
		},
		Image: "python:3.12-slim",
		Resources: &types.Resources{
			CPU:    1,
			Memory: 1,
		},
	}

	logChan := make(chan string, 100)
	go func() {
		for logLine := range logChan {
			fmt.Printf("[BUILD] %s\n", logLine)
		}
	}()

	sandbox, err := client.Create(ctx, params, options.WithTimeout(120*time.Second), options.WithLogChannel(logChan))
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		return
	}

	fmt.Printf("Created sandbox: %s (ID: %s)\n", sandbox.Name, sandbox.ID)

	// Clean up
	if err := sandbox.Delete(ctx); err != nil {
		fmt.Printf("Failed to delete sandbox: %v\n", err)
	}
}
