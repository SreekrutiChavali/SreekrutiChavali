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

var _ = options.Apply[options.CreateSandbox] // reference to avoid unused import

// ExampleVolumeService_List demonstrates listing volumes.
func ExampleVolumeService_List() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	volumes, err := client.Volume.List(ctx)
	if err != nil {
		fmt.Printf("Failed to list volumes: %v\n", err)
		return
	}

	fmt.Printf("Total volumes: %d\n", len(volumes))
	for _, vol := range volumes {
		fmt.Printf("  - %s (ID: %s)\n", vol.Name, vol.ID)
	}
}

// ExampleVolumeService_Create demonstrates creating a volume.
func ExampleVolumeService_Create() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Create a volume with a unique name
	volumeName := fmt.Sprintf("my-volume-%d", time.Now().Unix())
	volume, err := client.Volume.Create(ctx, volumeName)
	if err != nil {
		fmt.Printf("Failed to create volume: %v\n", err)
		return
	}

	fmt.Printf("Created volume: %s (ID: %s, State: %s)\n", volume.Name, volume.ID, volume.State)

	// Clean up
	if err := client.Volume.Delete(ctx, volume); err != nil {
		fmt.Printf("Failed to delete volume: %v\n", err)
	}
}

// ExampleVolumeService_WaitForReady demonstrates waiting for a volume to be ready.
func ExampleVolumeService_WaitForReady() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Create a volume
	volumeName := fmt.Sprintf("wait-volume-%d", time.Now().Unix())
	volume, err := client.Volume.Create(ctx, volumeName)
	if err != nil {
		fmt.Printf("Failed to create volume: %v\n", err)
		return
	}
	fmt.Printf("Created volume: %s (State: %s)\n", volume.Name, volume.State)

	// Wait for volume to be ready
	volume, err = client.Volume.WaitForReady(ctx, volume, 60*time.Second)
	if err != nil {
		fmt.Printf("Failed waiting for volume: %v\n", err)
		return
	}
	fmt.Printf("Volume is now ready (State: %s)\n", volume.State)

	// Clean up
	_ = client.Volume.Delete(ctx, volume)
}

// ExampleVolumeService_withSandbox demonstrates creating and using a volume with a sandbox.
func ExampleVolumeService_withSandbox() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Create a volume with a unique name
	volumeName := fmt.Sprintf("data-volume-%d", time.Now().Unix())
	fmt.Printf("Creating volume: %s\n", volumeName)
	volume, err := client.Volume.Create(ctx, volumeName)
	if err != nil {
		fmt.Printf("Failed to create volume: %v\n", err)
		return
	}
	fmt.Printf("Created volume: %s (ID: %s, State: %s)\n", volume.Name, volume.ID, volume.State)

	// Wait for volume to be ready
	volume, err = client.Volume.WaitForReady(ctx, volume, 60*time.Second)
	if err != nil {
		fmt.Printf("Failed waiting for volume: %v\n", err)
		return
	}
	fmt.Printf("Volume is now ready (State: %s)\n", volume.State)

	// Create a sandbox with the volume mounted
	fmt.Printf("Creating sandbox with volume ID: %s mounted at /data\n", volume.ID)
	params := types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Name:     "sandbox-with-volume",
			Language: types.CodeLanguagePython,
			Volumes: []types.VolumeMount{
				{
					VolumeID:  volume.ID,
					MountPath: "/data",
					Subpath:   nil,
				},
			},
		},
		Image: "python:3.12-slim",
	}

	sandbox, err := client.Create(ctx, params)
	if err != nil {
		fmt.Printf("Failed to create sandbox with volume: %v\n", err)
		_ = client.Volume.Delete(ctx, volume)
		return
	}
	fmt.Printf("Created sandbox: %s\n", sandbox.Name)

	// Verify volume is mounted
	result, err := sandbox.Process.ExecuteCommand(ctx, "ls -la /data")
	if err != nil {
		fmt.Printf("Failed to execute command: %v\n", err)
		return
	}
	fmt.Printf("Volume mounted at /data:\n%s\n", result.Result)

	// Write a file to the volume
	_, err = sandbox.Process.ExecuteCommand(ctx, "echo 'Hello from volume!' > /data/test.txt")
	if err != nil {
		fmt.Printf("Failed to write to volume: %v\n", err)
		return
	}
	fmt.Println("Wrote file to volume")

	// Read the file back
	result, err = sandbox.Process.ExecuteCommand(ctx, "cat /data/test.txt")
	if err != nil {
		fmt.Printf("Failed to read from volume: %v\n", err)
		return
	}
	fmt.Printf("File content: %s\n", result.Result)

	// Clean up
	_ = sandbox.Delete(ctx)
	_ = client.Volume.Delete(ctx, volume)
	fmt.Println("Done")
}

// ExampleVolumeService_withSubpath demonstrates using volume subpaths.
func ExampleVolumeService_withSubpath() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Create a volume
	volumeName := fmt.Sprintf("subpath-volume-%d", time.Now().Unix())
	volume, err := client.Volume.Create(ctx, volumeName)
	if err != nil {
		fmt.Printf("Failed to create volume: %v\n", err)
		return
	}

	volume, err = client.Volume.WaitForReady(ctx, volume, 60*time.Second)
	if err != nil {
		fmt.Printf("Failed waiting for volume: %v\n", err)
		return
	}

	// Mount only a subpath of the volume
	subpath := "app-data"
	params := types.ImageParams{
		SandboxBaseParams: types.SandboxBaseParams{
			Name:     "sandbox-with-subpath",
			Language: types.CodeLanguagePython,
			Volumes: []types.VolumeMount{
				{
					VolumeID:  volume.ID,
					MountPath: "/app/data",
					Subpath:   &subpath,
				},
			},
		},
		Image: "python:3.12-slim",
	}

	sandbox, err := client.Create(ctx, params)
	if err != nil {
		fmt.Printf("Failed to create sandbox: %v\n", err)
		_ = client.Volume.Delete(ctx, volume)
		return
	}

	fmt.Printf("Sandbox created with volume subpath '%s' mounted at /app/data\n", subpath)

	// Clean up
	_ = sandbox.Delete(ctx)
	_ = client.Volume.Delete(ctx, volume)
}
