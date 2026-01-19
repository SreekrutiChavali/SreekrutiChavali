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

// ExampleFileSystemService demonstrates file system operations.
func ExampleFileSystemService() {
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

	fmt.Printf("Created sandbox: %s\n", sandbox.Name)

	// Create a test file
	testContent := []byte("Hello, Daytona!\nThis is a test file.")
	testPath := "/tmp/test.txt"

	if err := sandbox.FileSystem.UploadFile(ctx, testContent, testPath); err != nil {
		fmt.Printf("Failed to upload file: %v\n", err)
		return
	}
	fmt.Printf("Uploaded file to %s\n", testPath)

	// Download the file
	downloadedContent, err := sandbox.FileSystem.DownloadFile(ctx, testPath, nil)
	if err != nil {
		fmt.Printf("Failed to download file: %v\n", err)
		return
	}
	fmt.Printf("Downloaded file content: %s\n", string(downloadedContent))

	// Create a folder
	folderPath := "/tmp/test-folder"
	if err := sandbox.FileSystem.CreateFolder(ctx, folderPath); err != nil {
		fmt.Printf("Failed to create folder: %v\n", err)
		return
	}
	fmt.Printf("Created folder at %s\n", folderPath)

	// List files in /tmp
	files, err := sandbox.FileSystem.ListFiles(ctx, "/tmp")
	if err != nil {
		fmt.Printf("Failed to list files: %v\n", err)
		return
	}
	fmt.Println("Files in /tmp:")
	for _, file := range files {
		fmt.Printf("  - %s (%d bytes)\n", file.Name, file.Size)
	}
}

// ExampleFileSystemService_UploadFile demonstrates uploading files to a sandbox.
func ExampleFileSystemService_UploadFile() {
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

	// Upload a Python script
	pythonScript := []byte(`#!/usr/bin/env python3
print("Hello from uploaded script!")
`)
	if err := sandbox.FileSystem.UploadFile(ctx, pythonScript, "/tmp/script.py"); err != nil {
		fmt.Printf("Failed to upload file: %v\n", err)
		return
	}
	fmt.Println("File uploaded successfully")

	// Execute the uploaded script
	result, err := sandbox.Process.ExecuteCommand(ctx, "python3 /tmp/script.py")
	if err != nil {
		fmt.Printf("Failed to execute script: %v\n", err)
		return
	}
	fmt.Printf("Script output: %s\n", result.Result)
}

// ExampleFileSystemService_DownloadFile demonstrates downloading files from a sandbox.
func ExampleFileSystemService_DownloadFile() {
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

	// Create a file via command
	_, err = sandbox.Process.ExecuteCommand(ctx, "echo 'Generated content' > /tmp/output.txt")
	if err != nil {
		fmt.Printf("Failed to create file: %v\n", err)
		return
	}

	// Download the file
	content, err := sandbox.FileSystem.DownloadFile(ctx, "/tmp/output.txt", nil)
	if err != nil {
		fmt.Printf("Failed to download file: %v\n", err)
		return
	}
	fmt.Printf("Downloaded content: %s\n", string(content))
}

// ExampleFileSystemService_ListFiles demonstrates listing files in a directory.
func ExampleFileSystemService_ListFiles() {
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

	// List files in the working directory
	workDir, err := sandbox.GetWorkingDir(ctx)
	if err != nil {
		fmt.Printf("Failed to get working directory: %v\n", err)
		return
	}

	files, err := sandbox.FileSystem.ListFiles(ctx, workDir)
	if err != nil {
		fmt.Printf("Failed to list files: %v\n", err)
		return
	}

	fmt.Printf("Files in %s:\n", workDir)
	for _, file := range files {
		fileType := "file"
		if file.IsDirectory {
			fileType = "dir"
		}
		fmt.Printf("  - %s (%s, %d bytes)\n", file.Name, fileType, file.Size)
	}
}
