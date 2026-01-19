// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona_test

import (
	"context"
	"fmt"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/daytona"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/options"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
	"github.com/google/uuid"
)

var _ = options.Apply[options.CreateSandbox] // reference to avoid unused import

// ExampleSnapshotService_List demonstrates listing snapshots.
func ExampleSnapshotService_List() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	page := 1
	limit := 5
	snapshots, err := client.Snapshot.List(ctx, &page, &limit)
	if err != nil {
		fmt.Printf("Failed to list snapshots: %v\n", err)
		return
	}

	fmt.Printf("Total snapshots: %d\n", snapshots.Total)
	for _, snap := range snapshots.Items {
		fmt.Printf("  - %s (State: %s)\n", snap.Name, snap.State)
	}
}

// ExampleSnapshotService_Create demonstrates creating a snapshot with log streaming.
func ExampleSnapshotService_Create() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	snapshotName := fmt.Sprintf("example-snapshot-%s", uuid.New().String())

	params := &types.CreateSnapshotParams{
		Name:  snapshotName,
		Image: "ubuntu:22.04",
		Resources: &types.Resources{
			CPU:    1,
			Memory: 1,
		},
	}

	// Create the snapshot and get the log channel
	snapshot, logChan, err := client.Snapshot.Create(ctx, params)
	if err != nil {
		fmt.Printf("Failed to create snapshot: %v\n", err)
		return
	}

	// Read logs from the channel until it's closed
	for logLine := range logChan {
		fmt.Println(logLine)
	}

	fmt.Printf("Snapshot created successfully!\n")
	fmt.Printf("  Name: %s\n", snapshot.Name)
	fmt.Printf("  ID: %s\n", snapshot.ID)
	fmt.Printf("  State: %s\n", snapshot.State)

	// Clean up
	if err := client.Snapshot.Delete(ctx, snapshot); err != nil {
		fmt.Printf("Warning: Failed to delete snapshot: %v\n", err)
	}
}

// ExampleSnapshotService_Create_withCustomImage demonstrates creating a snapshot with a custom Dockerfile.
func ExampleSnapshotService_Create_withCustomImage() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Build a custom image with Python and some packages
	image := daytona.Base("python:3.11-slim").
		Run("apt-get update && apt-get install -y git curl").
		Run("pip install --no-cache-dir requests numpy pandas")

	name := fmt.Sprintf("example-python-snapshot-%s", uuid.New().String())
	params := &types.CreateSnapshotParams{
		Name:  name,
		Image: image,
		Resources: &types.Resources{
			CPU:    1,
			Memory: 1,
		},
	}

	// Create the snapshot and get the log channel
	snapshot, logChan, err := client.Snapshot.Create(ctx, params)
	if err != nil {
		fmt.Printf("Failed to create snapshot: %v\n", err)
		return
	}

	// Read logs from the channel
	for logLine := range logChan {
		fmt.Printf("[BUILD] %s\n", logLine)
	}

	fmt.Printf("Custom snapshot created successfully!\n")
	fmt.Printf("  Name: %s\n", snapshot.Name)
	fmt.Printf("  State: %s\n", snapshot.State)

	// Clean up
	if err := client.Snapshot.Delete(ctx, snapshot); err != nil {
		fmt.Printf("Warning: Failed to delete snapshot: %v\n", err)
	}
}

// ExampleSnapshotService_pagination demonstrates paginating through snapshots.
func ExampleSnapshotService_pagination() {
	client, err := daytona.NewClient()
	if err != nil {
		fmt.Printf("Failed to create client: %v\n", err)
		return
	}

	ctx := context.Background()

	// Paginate through snapshots
	page := 1
	limit := 10

	snapshotList, err := client.Snapshot.List(ctx, &page, &limit)
	if err != nil {
		fmt.Printf("Failed to list snapshots: %v\n", err)
		return
	}

	fmt.Printf("Found %d snapshots\n", snapshotList.Total)
	fmt.Printf("Page: %d, Limit: %d\n", page, limit)
	for _, snapshot := range snapshotList.Items {
		fmt.Printf("  - %s (%s)\n", snapshot.Name, snapshot.ImageName)
	}

	// Get next page if available
	if int(snapshotList.Total) > page*limit {
		page = 2
		nextPage, err := client.Snapshot.List(ctx, &page, &limit)
		if err != nil {
			fmt.Printf("Failed to get next page: %v\n", err)
			return
		}
		fmt.Printf("\nPage 2 has %d snapshots\n", len(nextPage.Items))
	}
}
