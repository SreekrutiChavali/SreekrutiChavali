// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/daytona"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/options"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
)

// ExampleComputerUseService demonstrates desktop environment interactions.
func ExampleComputerUseService() {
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

	// Start the desktop environment
	fmt.Println("Starting desktop environment...")
	if err := sandbox.ComputerUse.Start(ctx); err != nil {
		fmt.Printf("Failed to start desktop environment: %v\n", err)
		return
	}
	fmt.Println("Desktop environment started")

	// Wait for desktop to be ready
	time.Sleep(3 * time.Second)

	// Check desktop status
	status, err := sandbox.ComputerUse.GetStatus(ctx)
	if err != nil {
		fmt.Printf("Failed to get desktop status: %v\n", err)
		return
	}
	fmt.Printf("Desktop status: %v\n", status)

	// Display Information
	displayInfo, err := sandbox.ComputerUse.Display().GetInfo(ctx)
	if err != nil {
		fmt.Printf("Failed to get display info: %v\n", err)
		return
	}
	fmt.Printf("Display info: %v\n", displayInfo)

	// Mouse Operations
	mousePos, err := sandbox.ComputerUse.Mouse().GetPosition(ctx)
	if err != nil {
		fmt.Printf("Failed to get mouse position: %v\n", err)
		return
	}
	fmt.Printf("Current mouse position: %v\n", mousePos)

	// Move mouse
	newPos, err := sandbox.ComputerUse.Mouse().Move(ctx, 100, 100)
	if err != nil {
		fmt.Printf("Failed to move mouse: %v\n", err)
		return
	}
	fmt.Printf("Moved mouse to: %v\n", newPos)

	// Click
	clickPos, err := sandbox.ComputerUse.Mouse().Click(ctx, 100, 100, nil, nil)
	if err != nil {
		fmt.Printf("Failed to click mouse: %v\n", err)
		return
	}
	fmt.Printf("Clicked at: %v\n", clickPos)

	// Keyboard Operations
	if err := sandbox.ComputerUse.Keyboard().Type(ctx, "Hello, Daytona!", nil); err != nil {
		fmt.Printf("Failed to type text: %v\n", err)
		return
	}
	fmt.Println("Typed: 'Hello, Daytona!'")

	// Press a key with modifiers
	modifiers := []string{"ctrl"}
	if err := sandbox.ComputerUse.Keyboard().Press(ctx, "c", modifiers); err != nil {
		fmt.Printf("Failed to press key: %v\n", err)
		return
	}
	fmt.Println("Pressed: Ctrl+C")

	// Take screenshot
	showCursor := true
	screenshot, err := sandbox.ComputerUse.Screenshot().TakeFullScreen(ctx, &showCursor)
	if err != nil {
		fmt.Printf("Failed to take screenshot: %v\n", err)
		return
	}
	fmt.Println("Screenshot taken")

	// Decode and save screenshot
	if screenshot.Image != "" {
		screenshotData, err := base64.StdEncoding.DecodeString(screenshot.Image)
		if err != nil {
			fmt.Printf("Failed to decode screenshot: %v\n", err)
		} else {
			fmt.Printf("Screenshot size: %d bytes\n", len(screenshotData))
		}
	}

	// Window Management
	windows, err := sandbox.ComputerUse.Display().GetWindows(ctx)
	if err != nil {
		fmt.Printf("Failed to get windows: %v\n", err)
		return
	}
	fmt.Printf("Open windows: %v\n", windows)

	// Stop the desktop environment
	if err := sandbox.ComputerUse.Stop(ctx); err != nil {
		fmt.Printf("Failed to stop desktop environment: %v\n", err)
		return
	}
	fmt.Println("Desktop environment stopped")
}

// ExampleComputerUseService_mouse demonstrates mouse operations.
func ExampleComputerUseService_mouse() {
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

	// Start desktop
	if err := sandbox.ComputerUse.Start(ctx); err != nil {
		fmt.Printf("Failed to start desktop: %v\n", err)
		return
	}
	defer func() { _ = sandbox.ComputerUse.Stop(ctx) }()
	time.Sleep(3 * time.Second)

	mouse := sandbox.ComputerUse.Mouse()

	// Get current position
	pos, err := mouse.GetPosition(ctx)
	if err != nil {
		fmt.Printf("Failed to get position: %v\n", err)
		return
	}
	fmt.Printf("Current position: %v\n", pos)

	// Move to position
	newPos, err := mouse.Move(ctx, 200, 200)
	if err != nil {
		fmt.Printf("Failed to move: %v\n", err)
		return
	}
	fmt.Printf("New position: %v\n", newPos)

	// Single click
	clickPos, err := mouse.Click(ctx, 200, 200, nil, nil)
	if err != nil {
		fmt.Printf("Failed to click: %v\n", err)
		return
	}
	fmt.Printf("Clicked at: %v\n", clickPos)

	// Double click with left button
	leftButton := "left"
	doubleClick := true
	_, err = mouse.Click(ctx, 250, 250, &leftButton, &doubleClick)
	if err != nil {
		fmt.Printf("Failed to double click: %v\n", err)
		return
	}
	fmt.Println("Double-clicked")

	// Drag operation
	dragResult, err := mouse.Drag(ctx, 100, 100, 300, 300, &leftButton)
	if err != nil {
		fmt.Printf("Failed to drag: %v\n", err)
		return
	}
	fmt.Printf("Dragged to: %v\n", dragResult)
}

// ExampleComputerUseService_keyboard demonstrates keyboard operations.
func ExampleComputerUseService_keyboard() {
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

	// Start desktop
	if err := sandbox.ComputerUse.Start(ctx); err != nil {
		fmt.Printf("Failed to start desktop: %v\n", err)
		return
	}
	defer func() { _ = sandbox.ComputerUse.Stop(ctx) }()
	time.Sleep(3 * time.Second)

	keyboard := sandbox.ComputerUse.Keyboard()

	// Type text
	if err := keyboard.Type(ctx, "Hello, World!", nil); err != nil {
		fmt.Printf("Failed to type: %v\n", err)
		return
	}
	fmt.Println("Typed text")

	// Type with delay between characters
	delay := 50 // milliseconds
	if err := keyboard.Type(ctx, "Slow typing...", &delay); err != nil {
		fmt.Printf("Failed to type with delay: %v\n", err)
		return
	}
	fmt.Println("Typed with delay")

	// Press single key with modifier
	if err := keyboard.Press(ctx, "c", []string{"ctrl"}); err != nil {
		fmt.Printf("Failed to press Ctrl+C: %v\n", err)
		return
	}
	fmt.Println("Pressed Ctrl+C")

	// Press key with multiple modifiers
	if err := keyboard.Press(ctx, "t", []string{"ctrl", "shift"}); err != nil {
		fmt.Printf("Failed to press Ctrl+Shift+T: %v\n", err)
		return
	}
	fmt.Println("Pressed Ctrl+Shift+T")

	// Execute hotkey
	if err := keyboard.Hotkey(ctx, "alt+tab"); err != nil {
		fmt.Printf("Failed to press Alt+Tab: %v\n", err)
		return
	}
	fmt.Println("Pressed Alt+Tab")
}

// ExampleComputerUseService_screenshot demonstrates screenshot operations.
func ExampleComputerUseService_screenshot() {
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

	// Start desktop
	if err := sandbox.ComputerUse.Start(ctx); err != nil {
		fmt.Printf("Failed to start desktop: %v\n", err)
		return
	}
	defer func() { _ = sandbox.ComputerUse.Stop(ctx) }()
	time.Sleep(3 * time.Second)

	screenshotService := sandbox.ComputerUse.Screenshot()

	// Take full screen screenshot with cursor visible
	showCursor := true
	screenshot, err := screenshotService.TakeFullScreen(ctx, &showCursor)
	if err != nil {
		fmt.Printf("Failed to take screenshot: %v\n", err)
		return
	}
	fmt.Println("Full screen screenshot taken")

	// Decode the base64 image
	if screenshot.Image != "" {
		imageData, err := base64.StdEncoding.DecodeString(screenshot.Image)
		if err != nil {
			fmt.Printf("Failed to decode: %v\n", err)
			return
		}
		fmt.Printf("Screenshot size: %d bytes\n", len(imageData))
	}
}

// ExampleComputerUseService_display demonstrates display operations.
func ExampleComputerUseService_display() {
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

	// Start desktop
	if err := sandbox.ComputerUse.Start(ctx); err != nil {
		fmt.Printf("Failed to start desktop: %v\n", err)
		return
	}
	defer func() { _ = sandbox.ComputerUse.Stop(ctx) }()
	time.Sleep(3 * time.Second)

	display := sandbox.ComputerUse.Display()

	// Get display info
	info, err := display.GetInfo(ctx)
	if err != nil {
		fmt.Printf("Failed to get display info: %v\n", err)
		return
	}
	fmt.Printf("Display info: %v\n", info)

	// Get open windows
	windows, err := display.GetWindows(ctx)
	if err != nil {
		fmt.Printf("Failed to get windows: %v\n", err)
		return
	}
	fmt.Printf("Open windows: %d\n", len(windows))
	for _, window := range windows {
		fmt.Printf("  - %v\n", window)
	}
}
