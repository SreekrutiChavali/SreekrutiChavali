// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"context"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/errors"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
	"github.com/daytonaio/daytona/libs/toolbox-api-go"
)

// ComputerUseService provides desktop automation operations for a sandbox
type ComputerUseService struct {
	toolboxClient *toolbox.APIClient

	mouse      *MouseService
	keyboard   *KeyboardService
	screenshot *ScreenshotService
	display    *DisplayService
}

// NewComputerUseService creates a new ComputerUseService
func NewComputerUseService(toolboxClient *toolbox.APIClient) *ComputerUseService {
	return &ComputerUseService{
		toolboxClient: toolboxClient,
	}
}

// Mouse returns the mouse service
func (c *ComputerUseService) Mouse() *MouseService {
	if c.mouse == nil {
		c.mouse = NewMouseService(c.toolboxClient)
	}
	return c.mouse
}

// Keyboard returns the keyboard service
func (c *ComputerUseService) Keyboard() *KeyboardService {
	if c.keyboard == nil {
		c.keyboard = NewKeyboardService(c.toolboxClient)
	}
	return c.keyboard
}

// Screenshot returns the screenshot service
func (c *ComputerUseService) Screenshot() *ScreenshotService {
	if c.screenshot == nil {
		c.screenshot = NewScreenshotService(c.toolboxClient)
	}
	return c.screenshot
}

// Display returns the display service
func (c *ComputerUseService) Display() *DisplayService {
	if c.display == nil {
		c.display = NewDisplayService(c.toolboxClient)
	}
	return c.display
}

// Start starts the desktop environment
func (c *ComputerUseService) Start(ctx context.Context) error {
	_, httpResp, err := c.toolboxClient.ComputerUseAPI.StartComputerUse(ctx).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// Stop stops the desktop environment
func (c *ComputerUseService) Stop(ctx context.Context) error {
	_, httpResp, err := c.toolboxClient.ComputerUseAPI.StopComputerUse(ctx).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// GetStatus gets the desktop environment status
func (c *ComputerUseService) GetStatus(ctx context.Context) (map[string]any, error) {
	status, httpResp, err := c.toolboxClient.ComputerUseAPI.GetComputerUseStatus(ctx).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	result := make(map[string]any)
	if status.Status != nil {
		result["status"] = status.GetStatus()
	}

	return result, nil
}

// MouseService provides mouse operations
type MouseService struct {
	toolboxClient *toolbox.APIClient
}

// NewMouseService creates a new MouseService
func NewMouseService(toolboxClient *toolbox.APIClient) *MouseService {
	return &MouseService{
		toolboxClient: toolboxClient,
	}
}

// GetPosition gets the current cursor position
func (m *MouseService) GetPosition(ctx context.Context) (map[string]any, error) {
	pos, httpResp, err := m.toolboxClient.ComputerUseAPI.GetMousePosition(ctx).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	return map[string]any{
		"x": pos.GetX(),
		"y": pos.GetY(),
	}, nil
}

// Move moves the cursor
func (m *MouseService) Move(ctx context.Context, x, y int) (map[string]any, error) {
	req := toolbox.NewMouseMoveRequest()
	xInt32 := int32(x)
	yInt32 := int32(y)
	req.SetX(xInt32)
	req.SetY(yInt32)

	pos, httpResp, err := m.toolboxClient.ComputerUseAPI.MoveMouse(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	return map[string]any{
		"x": pos.GetX(),
		"y": pos.GetY(),
	}, nil
}

// Click clicks the mouse
func (m *MouseService) Click(ctx context.Context, x, y int, button *string, double *bool) (map[string]any, error) {
	req := toolbox.NewMouseClickRequest()
	xInt32 := int32(x)
	yInt32 := int32(y)
	req.SetX(xInt32)
	req.SetY(yInt32)
	if button != nil {
		req.SetButton(*button)
	}
	if double != nil {
		req.SetDouble(*double)
	}

	result, httpResp, err := m.toolboxClient.ComputerUseAPI.Click(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	return map[string]any{
		"x": result.GetX(),
		"y": result.GetY(),
	}, nil
}

// Drag drags the mouse
func (m *MouseService) Drag(ctx context.Context, startX, startY, endX, endY int, button *string) (map[string]any, error) {
	req := toolbox.NewMouseDragRequest()
	req.SetStartX(int32(startX))
	req.SetStartY(int32(startY))
	req.SetEndX(int32(endX))
	req.SetEndY(int32(endY))
	if button != nil {
		req.SetButton(*button)
	}

	result, httpResp, err := m.toolboxClient.ComputerUseAPI.Drag(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	// MouseDragResponse only returns final position
	return map[string]any{
		"x": result.GetX(),
		"y": result.GetY(),
	}, nil
}

// Scroll scrolls the mouse wheel
func (m *MouseService) Scroll(ctx context.Context, x, y int, direction string, amount *int) (bool, error) {
	req := toolbox.NewMouseScrollRequest()
	req.SetX(int32(x))
	req.SetY(int32(y))
	req.SetDirection(direction)
	if amount != nil {
		req.SetAmount(int32(*amount))
	}

	result, httpResp, err := m.toolboxClient.ComputerUseAPI.Scroll(ctx).Request(*req).Execute()
	if err != nil {
		return false, errors.ConvertToolboxError(err, httpResp)
	}

	return result.GetSuccess(), nil
}

// KeyboardService provides keyboard operations
type KeyboardService struct {
	toolboxClient *toolbox.APIClient
}

// NewKeyboardService creates a new KeyboardService
func NewKeyboardService(toolboxClient *toolbox.APIClient) *KeyboardService {
	return &KeyboardService{
		toolboxClient: toolboxClient,
	}
}

// Type types text
func (k *KeyboardService) Type(ctx context.Context, text string, delay *int) error {
	req := toolbox.NewKeyboardTypeRequest()
	req.SetText(text)
	if delay != nil {
		req.SetDelay(int32(*delay))
	}

	_, httpResp, err := k.toolboxClient.ComputerUseAPI.TypeText(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// Press presses a key with modifiers
func (k *KeyboardService) Press(ctx context.Context, key string, modifiers []string) error {
	req := toolbox.NewKeyboardPressRequest()
	req.SetKey(key)
	if modifiers != nil {
		req.SetModifiers(modifiers)
	}

	_, httpResp, err := k.toolboxClient.ComputerUseAPI.PressKey(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// Hotkey executes a keyboard hotkey
func (k *KeyboardService) Hotkey(ctx context.Context, keys string) error {
	req := toolbox.NewKeyboardHotkeyRequest()
	req.SetKeys(keys)

	_, httpResp, err := k.toolboxClient.ComputerUseAPI.PressHotkey(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// ScreenshotService provides screenshot operations
type ScreenshotService struct {
	toolboxClient *toolbox.APIClient
}

// NewScreenshotService creates a new ScreenshotService
func NewScreenshotService(toolboxClient *toolbox.APIClient) *ScreenshotService {
	return &ScreenshotService{
		toolboxClient: toolboxClient,
	}
}

// TakeFullScreen takes a full screen screenshot
func (s *ScreenshotService) TakeFullScreen(ctx context.Context, showCursor *bool) (*types.ScreenshotResponse, error) {
	req := s.toolboxClient.ComputerUseAPI.TakeScreenshot(ctx)
	if showCursor != nil {
		req = req.ShowCursor(*showCursor)
	}

	result, httpResp, err := req.Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Note: Toolbox API returns screenshot but not width/height separately
	// Width and height would need to be parsed from the image data if needed
	return &types.ScreenshotResponse{
		Image:     result.GetScreenshot(),
		Width:     0, // Not provided by toolbox API
		Height:    0, // Not provided by toolbox API
		SizeBytes: convertInt32PtrToIntPtr(result.SizeBytes),
	}, nil
}

// TakeRegion takes a regional screenshot
func (s *ScreenshotService) TakeRegion(ctx context.Context, region types.ScreenshotRegion, showCursor *bool) (*types.ScreenshotResponse, error) {
	req := s.toolboxClient.ComputerUseAPI.TakeRegionScreenshot(ctx).
		X(int32(region.X)).
		Y(int32(region.Y)).
		Width(int32(region.Width)).
		Height(int32(region.Height))

	if showCursor != nil {
		req = req.ShowCursor(*showCursor)
	}

	result, httpResp, err := req.Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Note: Toolbox API returns screenshot but not width/height separately
	// The region dimensions are known from the request parameters
	return &types.ScreenshotResponse{
		Image:     result.GetScreenshot(),
		Width:     region.Width,
		Height:    region.Height,
		SizeBytes: convertInt32PtrToIntPtr(result.SizeBytes),
	}, nil
}

// Helper function to convert *int32 to *int
func convertInt32PtrToIntPtr(i *int32) *int {
	if i == nil {
		return nil
	}
	val := int(*i)
	return &val
}

// DisplayService provides display information operations
type DisplayService struct {
	toolboxClient *toolbox.APIClient
}

// NewDisplayService creates a new DisplayService
func NewDisplayService(toolboxClient *toolbox.APIClient) *DisplayService {
	return &DisplayService{
		toolboxClient: toolboxClient,
	}
}

// GetInfo gets display information
func (d *DisplayService) GetInfo(ctx context.Context) (map[string]any, error) {
	info, httpResp, err := d.toolboxClient.ComputerUseAPI.GetDisplayInfo(ctx).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	return map[string]any{
		"displays": info.GetDisplays(),
	}, nil
}

// GetWindows gets the list of windows
func (d *DisplayService) GetWindows(ctx context.Context) (map[string]any, error) {
	windows, httpResp, err := d.toolboxClient.ComputerUseAPI.GetWindows(ctx).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	return map[string]any{
		"windows": windows.GetWindows(),
	}, nil
}
