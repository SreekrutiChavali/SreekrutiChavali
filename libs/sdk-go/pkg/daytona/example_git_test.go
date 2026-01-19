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

// ExampleGitService demonstrates Git operations.
func ExampleGitService() {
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

	// Create directory for repo
	repoPath := "/tmp/test-repo"
	if err := sandbox.FileSystem.CreateFolder(ctx, repoPath); err != nil {
		fmt.Printf("Failed to create repo directory: %v\n", err)
		return
	}

	// Clone a public repository
	repoURL := "https://github.com/daytonaio/daytona.git"
	fmt.Printf("Cloning %s...\n", repoURL)
	if err := sandbox.Git.Clone(ctx, repoURL, repoPath); err != nil {
		fmt.Printf("Failed to clone repository: %v\n", err)
		return
	}
	fmt.Println("Repository cloned")

	// Get status
	status, err := sandbox.Git.Status(ctx, repoPath)
	if err != nil {
		fmt.Printf("Failed to get git status: %v\n", err)
		return
	}
	fmt.Printf("Current branch: %s\n", status.CurrentBranch)

	// List branches
	branches, err := sandbox.Git.Branches(ctx, repoPath)
	if err != nil {
		fmt.Printf("Failed to list branches: %v\n", err)
		return
	}
	fmt.Printf("Branches: %v\n", branches)
}

// ExampleGitService_Clone demonstrates cloning a repository.
func ExampleGitService_Clone() {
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

	repoPath := "/tmp/my-repo"
	if err := sandbox.FileSystem.CreateFolder(ctx, repoPath); err != nil {
		fmt.Printf("Failed to create repo directory: %v\n", err)
		return
	}

	// Clone with default options
	err = sandbox.Git.Clone(ctx, "https://github.com/octocat/Hello-World.git", repoPath)
	if err != nil {
		fmt.Printf("Failed to clone: %v\n", err)
		return
	}
	fmt.Println("Repository cloned successfully")

	// Clone with options (branch, credentials)
	// err = sandbox.Git.Clone(ctx, repoURL, repoPath,
	// 	daytona.WithBranch("main"),
	// 	daytona.WithUsername("user"),
	// 	daytona.WithPassword("pass"),
	// )
}

// ExampleGitService_Status demonstrates getting repository status.
func ExampleGitService_Status() {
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

	// Initialize a new git repo
	repoPath := "/tmp/new-repo"
	_, _ = sandbox.Process.ExecuteCommand(ctx, fmt.Sprintf("mkdir -p %s && cd %s && git init && git config user.email 'test@test.com' && git config user.name 'Test'", repoPath, repoPath))

	// Create a file and commit
	_, _ = sandbox.Process.ExecuteCommand(ctx, fmt.Sprintf("cd %s && echo 'hello' > file.txt && git add . && git commit -m 'Initial commit'", repoPath))

	// Get status
	status, err := sandbox.Git.Status(ctx, repoPath)
	if err != nil {
		fmt.Printf("Failed to get status: %v\n", err)
		return
	}

	fmt.Printf("Current branch: %s\n", status.CurrentBranch)
	fmt.Printf("File count: %d\n", len(status.FileStatus))
}

// ExampleGitService_Branches demonstrates listing branches.
func ExampleGitService_Branches() {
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

	// Clone a repository first
	repoPath := "/tmp/branch-test"
	_ = sandbox.FileSystem.CreateFolder(ctx, repoPath)
	_ = sandbox.Git.Clone(ctx, "https://github.com/octocat/Hello-World.git", repoPath)

	// List branches
	branches, err := sandbox.Git.Branches(ctx, repoPath)
	if err != nil {
		fmt.Printf("Failed to list branches: %v\n", err)
		return
	}

	fmt.Println("Branches:")
	for _, branch := range branches {
		fmt.Printf("  - %s\n", branch)
	}
}
