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

// ExampleProcessService_ExecuteCommand demonstrates executing commands in a sandbox.
func ExampleProcessService_ExecuteCommand() {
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

	// Execute a simple command
	result, err := sandbox.Process.ExecuteCommand(ctx, "echo \"Hello World from exec!\"")
	if err != nil {
		fmt.Printf("Failed to execute command: %v\n", err)
		return
	}

	if result.ExitCode != 0 {
		fmt.Printf("Command failed with exit code %d: %s\n", result.ExitCode, result.Result)
	} else {
		fmt.Printf("Command output: %s\n", result.Result)
	}
}

// ExampleProcessService_sessions demonstrates using exec sessions.
func ExampleProcessService_sessions() {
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

	// Create an exec session
	sessionID := "exec-session-1"
	err = sandbox.Process.CreateSession(ctx, sessionID)
	if err != nil {
		fmt.Printf("Failed to create session: %v\n", err)
		return
	}
	fmt.Printf("Created session: %s\n", sessionID)

	// Get session details
	sessionDetails, err := sandbox.Process.GetSession(ctx, sessionID)
	if err != nil {
		fmt.Printf("Failed to get session: %v\n", err)
		return
	}
	fmt.Printf("Session details: %+v\n", sessionDetails)

	// Execute a command to set an environment variable
	cmd1, err := sandbox.Process.ExecuteSessionCommand(ctx, sessionID, "export FOO=BAR", false)
	if err != nil {
		fmt.Printf("Failed to execute session command: %v\n", err)
		return
	}
	fmt.Printf("Command executed (ID: %s)\n", cmd1["id"])

	// Execute a second command to verify environment variable persists
	cmd2, err := sandbox.Process.ExecuteSessionCommand(ctx, sessionID, "echo $FOO", false)
	if err != nil {
		fmt.Printf("Failed to execute second command: %v\n", err)
		return
	}
	if stdout, ok := cmd2["stdout"].(string); ok {
		fmt.Printf("FOO=%s\n", stdout)
	}

	// Get command logs
	cmdID, _ := cmd2["id"].(string)
	logs, err := sandbox.Process.GetSessionCommandLogs(ctx, sessionID, cmdID)
	if err != nil {
		fmt.Printf("Failed to get command logs: %v\n", err)
		return
	}
	if logContent, ok := logs["logs"].(string); ok {
		fmt.Printf("Command logs: %s\n", logContent)
	}

	// Delete the session
	if err := sandbox.Process.DeleteSession(ctx, sessionID); err != nil {
		fmt.Printf("Failed to delete session: %v\n", err)
	}
	fmt.Println("Session deleted")
}

// ExampleProcessService_asyncCommand demonstrates async command execution with sessions.
func ExampleProcessService_asyncCommand() {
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

	// Create a session for async commands
	sessionID := "exec-session-async"
	err = sandbox.Process.CreateSession(ctx, sessionID)
	if err != nil {
		fmt.Printf("Failed to create session: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Process.DeleteSession(ctx, sessionID) }()

	// Execute a long running command asynchronously
	cmd := `counter=1; while (( counter <= 3 )); do echo "Count: $counter"; ((counter++)); sleep 1; done`
	cmdResult, err := sandbox.Process.ExecuteSessionCommand(ctx, sessionID, cmd, true)
	if err != nil {
		fmt.Printf("Failed to execute async command: %v\n", err)
		return
	}

	cmdID, _ := cmdResult["id"].(string)
	fmt.Printf("Command started with ID: %s\n", cmdID)

	// Wait for command to complete
	time.Sleep(4 * time.Second)

	// Get command status
	cmdStatus, err := sandbox.Process.GetSessionCommand(ctx, sessionID, cmdID)
	if err != nil {
		fmt.Printf("Failed to get command status: %v\n", err)
		return
	}
	fmt.Printf("Command status: %+v\n", cmdStatus)

	// Get logs after completion
	logsAsync, err := sandbox.Process.GetSessionCommandLogs(ctx, sessionID, cmdID)
	if err != nil {
		fmt.Printf("Failed to get logs: %v\n", err)
		return
	}
	if logContent, ok := logsAsync["logs"].(string); ok {
		fmt.Printf("Command logs:\n%s\n", logContent)
	}
}

// ExampleProcessService_streamLogs demonstrates streaming command logs.
func ExampleProcessService_streamLogs() {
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

	// Create a session for running async commands
	sessionID := "stream-logs-session"
	err = sandbox.Process.CreateSession(ctx, sessionID)
	if err != nil {
		fmt.Printf("Failed to create session: %v\n", err)
		return
	}
	defer func() { _ = sandbox.Process.DeleteSession(ctx, sessionID) }()

	// Execute a command that produces output over time
	cmd := `for i in 1 2 3 4 5; do
		echo "stdout: iteration $i"
		echo "stderr: error message $i" >&2
		sleep 1
	done
	echo "stdout: done!"`

	cmdResult, err := sandbox.Process.ExecuteSessionCommand(ctx, sessionID, cmd, true)
	if err != nil {
		fmt.Printf("Failed to execute async command: %v\n", err)
		return
	}

	cmdID, _ := cmdResult["id"].(string)
	fmt.Printf("Command started with ID: %s\n", cmdID)

	// Create buffered channels for stdout and stderr
	stdout := make(chan string, 100)
	stderr := make(chan string, 100)

	// Start streaming in a goroutine
	streamErr := make(chan error, 1)
	go func() {
		err := sandbox.Process.GetSessionCommandLogsStream(ctx, sessionID, cmdID, stdout, stderr)
		streamErr <- err
	}()

	// Read from channels until both are closed
	stdoutOpen, stderrOpen := true, true
	for stdoutOpen || stderrOpen {
		select {
		case chunk, ok := <-stdout:
			if !ok {
				stdoutOpen = false
			} else {
				fmt.Printf("[STDOUT] %s", chunk)
			}
		case chunk, ok := <-stderr:
			if !ok {
				stderrOpen = false
			} else {
				fmt.Printf("[STDERR] %s", chunk)
			}
		}
	}

	// Check for streaming errors
	if err := <-streamErr; err != nil {
		fmt.Printf("Stream ended with error: %v\n", err)
	} else {
		fmt.Println("Stream completed successfully!")
	}
}

// ExampleProcessService_CreatePty demonstrates creating and using a PTY session.
func ExampleProcessService_CreatePty() {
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

	fmt.Printf("Created sandbox: %s\n", sandbox.ID)

	// Create a PTY session
	handle, err := sandbox.Process.CreatePty(ctx, "demo-session")
	if err != nil {
		fmt.Printf("Failed to create PTY: %v\n", err)
		return
	}
	defer func() { _ = handle.Disconnect() }()

	// Wait for connection
	if err := handle.WaitForConnection(ctx); err != nil {
		fmt.Printf("Failed to wait for connection: %v\n", err)
		return
	}
	fmt.Println("Connected to PTY")

	// Read output from the channel
	go func() {
		for data := range handle.DataChan() {
			fmt.Print(string(data))
		}
	}()

	// Send some commands
	_ = handle.SendInput([]byte("echo 'Hello from PTY!'\n"))
	_ = handle.SendInput([]byte("pwd\n"))
	_ = handle.SendInput([]byte("ls -la\n"))
	_ = handle.SendInput([]byte("exit\n"))

	// Wait for the PTY to exit
	result, err := handle.Wait(ctx)
	if err != nil {
		fmt.Printf("Failed to wait for PTY: %v\n", err)
		return
	}

	fmt.Printf("\nPTY exited with code: %d\n", *result.ExitCode)
}
