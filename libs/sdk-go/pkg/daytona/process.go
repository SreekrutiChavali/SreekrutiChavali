// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/common"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/errors"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
	"github.com/daytonaio/daytona/libs/toolbox-api-go"
	"github.com/gorilla/websocket"
)

// 3-byte multiplexing markers inserted by the shell labelers
var (
	stdoutPrefixBytes = []byte{0x01, 0x01, 0x01}
	stderrPrefixBytes = []byte{0x02, 0x02, 0x02}
)

const maxPrefixLen = 3

// ProcessService provides process execution operations for a sandbox
type ProcessService struct {
	toolboxClient *toolbox.APIClient
}

// NewProcessService creates a new ProcessService
func NewProcessService(toolboxClient *toolbox.APIClient) *ProcessService {
	return &ProcessService{
		toolboxClient: toolboxClient,
	}
}

// ExecuteCommandOptions holds optional parameters for ExecuteCommand
type ExecuteCommandOptions struct {
	cwd     *string
	env     map[string]string
	timeout *time.Duration
}

// ExecuteCommandOption is a functional option for configuring ExecuteCommand
type ExecuteCommandOption func(*ExecuteCommandOptions)

// WithCwd sets the working directory for the command
func WithCwd(cwd string) ExecuteCommandOption {
	return func(opts *ExecuteCommandOptions) {
		opts.cwd = &cwd
	}
}

// WithCommandEnv sets environment variables for the command
func WithCommandEnv(env map[string]string) ExecuteCommandOption {
	return func(opts *ExecuteCommandOptions) {
		opts.env = env
	}
}

// WithExecuteTimeout sets the timeout for the command execution
func WithExecuteTimeout(timeout time.Duration) ExecuteCommandOption {
	return func(opts *ExecuteCommandOptions) {
		opts.timeout = &timeout
	}
}

// ExecuteCommand executes a shell command
func (p *ProcessService) ExecuteCommand(ctx context.Context, command string, options ...ExecuteCommandOption) (*types.ExecuteResponse, error) {
	// Apply options
	opts := &ExecuteCommandOptions{}
	for _, opt := range options {
		opt(opts)
	}

	req := toolbox.NewExecuteRequest(command)
	if opts.cwd != nil {
		req.SetCwd(*opts.cwd)
	}
	if opts.timeout != nil {
		req.SetTimeout(int32(opts.timeout.Seconds()))
	}
	// Note: env parameter not supported in current toolbox API

	resp, httpResp, err := p.toolboxClient.ProcessAPI.ExecuteCommand(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	exitCode := 0
	if resp.ExitCode != nil {
		exitCode = int(*resp.ExitCode)
	}

	return &types.ExecuteResponse{
		ExitCode: exitCode,
		Result:   resp.Result,
	}, nil
}

// CodeRunOptions holds optional parameters for CodeRun
type CodeRunOptions struct {
	params  *types.CodeRunParams
	timeout *time.Duration
}

// CodeRunOption is a functional option for configuring CodeRun
type CodeRunOption func(*CodeRunOptions)

// WithCodeRunParams sets the code run parameters
func WithCodeRunParams(params types.CodeRunParams) CodeRunOption {
	return func(opts *CodeRunOptions) {
		opts.params = &params
	}
}

// WithCodeRunTimeout sets the timeout for code execution
func WithCodeRunTimeout(timeout time.Duration) CodeRunOption {
	return func(opts *CodeRunOptions) {
		opts.timeout = &timeout
	}
}

// CodeRun executes code in a language-specific way
// NOTE: This method is currently unavailable as the toolbox-api-go does not expose a CodeRun endpoint.
// For code execution, use ExecuteCommand() or the InterpreterAPI via CodeInterpreter service.
// TODO: Reimplement this method once toolbox API supports it, or remove it in next major version.
func (p *ProcessService) CodeRun(ctx context.Context, code string, options ...CodeRunOption) (*types.ExecuteResponse, error) {
	return nil, errors.NewDaytonaError("CodeRun is not supported by the current toolbox API. Use ExecuteCommand() or CodeInterpreter service instead.", 0, nil)
}

// CreateSession creates a named session
func (p *ProcessService) CreateSession(ctx context.Context, sessionID string) error {
	req := toolbox.NewCreateSessionRequest(sessionID)
	httpResp, err := p.toolboxClient.ProcessAPI.CreateSession(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// GetSession gets session information
func (p *ProcessService) GetSession(ctx context.Context, sessionID string) (map[string]any, error) {
	resp, httpResp, err := p.toolboxClient.ProcessAPI.GetSession(ctx, sessionID).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	return map[string]any{
		"sessionId": resp.GetSessionId(),
		"commands":  resp.GetCommands(),
	}, nil
}

// DeleteSession deletes a session
func (p *ProcessService) DeleteSession(ctx context.Context, sessionID string) error {
	httpResp, err := p.toolboxClient.ProcessAPI.DeleteSession(ctx, sessionID).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// ListSessions lists all sessions
func (p *ProcessService) ListSessions(ctx context.Context) ([]map[string]any, error) {
	resp, httpResp, err := p.toolboxClient.ProcessAPI.ListSessions(ctx).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map array for backward compatibility
	result := make([]map[string]any, len(resp))
	for i, session := range resp {
		result[i] = map[string]any{
			"sessionId": session.GetSessionId(),
			"commands":  session.GetCommands(),
		}
	}

	return result, nil
}

// ExecuteSessionCommand executes a command in a session
func (p *ProcessService) ExecuteSessionCommand(ctx context.Context, sessionID, command string, runAsync bool) (map[string]any, error) {
	req := toolbox.NewSessionExecuteRequest(command)
	req.SetRunAsync(runAsync)
	resp, httpResp, err := p.toolboxClient.ProcessAPI.SessionExecuteCommand(ctx, sessionID).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	result := map[string]any{
		"id": resp.GetCmdId(),
	}
	if resp.ExitCode != nil {
		result["exitCode"] = resp.GetExitCode()
	}
	if resp.Stdout != nil {
		result["stdout"] = resp.GetStdout()
	}
	if resp.Stderr != nil {
		result["stderr"] = resp.GetStderr()
	}

	return result, nil
}

// GetSessionCommand gets the status of a command
func (p *ProcessService) GetSessionCommand(ctx context.Context, sessionID, commandID string) (map[string]any, error) {
	resp, httpResp, err := p.toolboxClient.ProcessAPI.GetSessionCommand(ctx, sessionID, commandID).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	result := map[string]any{
		"id":      resp.GetId(),
		"command": resp.GetCommand(),
	}
	if resp.ExitCode != nil {
		result["exitCode"] = resp.GetExitCode()
	}

	return result, nil
}

// GetSessionCommandLogs gets the logs of a command
func (p *ProcessService) GetSessionCommandLogs(ctx context.Context, sessionID, commandID string) (map[string]any, error) {
	logs, httpResp, err := p.toolboxClient.ProcessAPI.GetSessionCommandLogs(ctx, sessionID, commandID).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	// The API returns logs as a plain string, so we return it as "logs"
	return map[string]any{
		"logs": logs,
	}, nil
}

// GetSessionCommandLogsStream streams the logs of a command as they become available.
// The stdout and stderr channels receive log chunks as strings.
// Both channels are closed when the stream ends or an error occurs.
// The caller should provide buffered channels to avoid blocking.
//
// Example:
//
//	stdout := make(chan string, 100)
//	stderr := make(chan string, 100)
//
//	go func() {
//		err := process.GetSessionCommandLogsStream(ctx, sessionID, commandID, stdout, stderr)
//		if err != nil {
//			log.Printf("Stream error: %v", err)
//		}
//	}()
//
//	for {
//		select {
//		case chunk, ok := <-stdout:
//			if !ok {
//				stdout = nil
//			} else {
//				fmt.Print(chunk)
//			}
//		case chunk, ok := <-stderr:
//			if !ok {
//				stderr = nil
//			} else {
//				fmt.Fprint(os.Stderr, chunk)
//			}
//		}
//		if stdout == nil && stderr == nil {
//			break
//		}
//	}
func (p *ProcessService) GetSessionCommandLogsStream(ctx context.Context, sessionID, commandID string, stdout, stderr chan<- string) error {
	defer func() {
		close(stdout)
		close(stderr)
	}()

	// Convert HTTP URL to WebSocket URL
	httpURL := p.toolboxClient.GetConfig().Servers[0].URL
	wsURL := common.ConvertToWebSocketURL(httpURL)

	// Get authentication headers from the toolbox client configuration
	headers := make(map[string][]string)
	cfg := p.toolboxClient.GetConfig()
	for key, value := range cfg.DefaultHeader {
		headers[key] = []string{value}
	}

	// Connect to WebSocket with follow=true to stream logs
	wsEndpoint := fmt.Sprintf("%s/process/session/%s/command/%s/logs?follow=true", wsURL, sessionID, commandID)
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsEndpoint, headers)
	if err != nil {
		return errors.NewDaytonaError(fmt.Sprintf("Failed to connect to log stream: %v", err), 0, nil)
	}
	defer conn.Close()

	// Process the WebSocket stream and demux stdout/stderr
	return processWebsocketStream(ctx, conn, stdout, stderr)
}

// processWebsocketStream demultiplexes a WebSocket stream into separate stdout and stderr channels.
func processWebsocketStream(ctx context.Context, conn *websocket.Conn, stdout, stderr chan<- string) error {
	var buf []byte
	var currentType string // "", "stdout", or "stderr"

	flush := func() {
		if len(buf) > 0 && currentType != "" {
			flushToChannel(buf, currentType, stdout, stderr)
			buf = nil
		}
	}

	for {
		select {
		case <-ctx.Done():
			flush()
			return ctx.Err()
		default:
		}

		// Read message from WebSocket
		_, message, err := conn.ReadMessage()
		if err != nil {
			flush()
			// Handle normal closure
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				return nil
			}
			return errors.NewDaytonaError(fmt.Sprintf("WebSocket read error: %v", err), 0, nil)
		}

		// Nothing to process, continue
		if len(message) == 0 {
			continue
		}

		buf = append(buf, message...)

		// Process buffer looking for markers
		for {
			stdoutIdx := bytes.Index(buf, stdoutPrefixBytes)
			stderrIdx := bytes.Index(buf, stderrPrefixBytes)

			// Find nearest marker
			nextIdx := -1
			var nextType string
			var markerLen int

			if stdoutIdx != -1 && (stderrIdx == -1 || stdoutIdx < stderrIdx) {
				nextIdx, nextType, markerLen = stdoutIdx, "stdout", len(stdoutPrefixBytes)
			} else if stderrIdx != -1 {
				nextIdx, nextType, markerLen = stderrIdx, "stderr", len(stderrPrefixBytes)
			}

			if nextIdx == -1 {
				// No marker found - emit all but last (maxPrefixLen-1) bytes
				// to handle potential partial marker split across messages
				if len(buf) > maxPrefixLen-1 {
					emitLen := len(buf) - (maxPrefixLen - 1)
					if currentType != "" {
						flushToChannel(buf[:emitLen], currentType, stdout, stderr)
					}
					buf = buf[emitLen:]
				}
				break
			}

			// Emit bytes before marker
			if nextIdx > 0 && currentType != "" {
				flushToChannel(buf[:nextIdx], currentType, stdout, stderr)
			}

			// Skip marker and switch type
			buf = buf[nextIdx+markerLen:]
			currentType = nextType
		}
	}
}

// flushToChannel sends data to the appropriate channel based on the data type
func flushToChannel(data []byte, dataType string, stdout, stderr chan<- string) {
	if len(data) == 0 {
		return
	}
	text := string(data)
	switch dataType {
	case "stdout":
		stdout <- text
	case "stderr":
		stderr <- text
	default:
		// Drop unknown data type
	}
}

// PtySessionOptions holds optional parameters for CreatePtySession
type PtySessionOptions struct {
	ptySize *types.PtySize
	env     map[string]string
}

// PtySessionOption is a functional option for configuring PtySession
type PtySessionOption func(*PtySessionOptions)

// WithSize sets the PTY terminal size
func WithSize(size types.PtySize) PtySessionOption {
	return func(opts *PtySessionOptions) {
		opts.ptySize = &size
	}
}

// WithPtyEnv sets environment variables for the PTY session
func WithPtyEnv(env map[string]string) PtySessionOption {
	return func(opts *PtySessionOptions) {
		opts.env = env
	}
}

// CreatePtySession creates a PTY session
func (p *ProcessService) CreatePtySession(ctx context.Context, id string, options ...PtySessionOption) (*types.PtySessionInfo, error) {
	// Apply options
	opts := &PtySessionOptions{}
	for _, opt := range options {
		opt(opts)
	}

	req := toolbox.NewPtyCreateRequest()
	if id != "" {
		req.SetId(id)
	}
	if opts.ptySize != nil {
		req.SetRows(int32(opts.ptySize.Rows))
		req.SetCols(int32(opts.ptySize.Cols))
	}
	if opts.env != nil {
		req.SetEnvs(opts.env)
	}

	resp, httpResp, err := p.toolboxClient.ProcessAPI.CreatePtySession(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Return the session info with the created session ID and requested size
	result := &types.PtySessionInfo{
		ID: resp.GetSessionId(),
	}
	if opts.ptySize != nil {
		result.Rows = opts.ptySize.Rows
		result.Cols = opts.ptySize.Cols
	}

	return result, nil
}

// ListPtySessions lists all PTY sessions
func (p *ProcessService) ListPtySessions(ctx context.Context) ([]*types.PtySessionInfo, error) {
	resp, httpResp, err := p.toolboxClient.ProcessAPI.ListPtySessions(ctx).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	sessions := resp.GetSessions()
	result := make([]*types.PtySessionInfo, len(sessions))
	for i, session := range sessions {
		result[i] = &types.PtySessionInfo{
			ID:   session.GetId(),
			Rows: int(session.GetRows()),
			Cols: int(session.GetCols()),
		}
	}

	return result, nil
}

// GetPtySessionInfo gets PTY session information
func (p *ProcessService) GetPtySessionInfo(ctx context.Context, sessionID string) (*types.PtySessionInfo, error) {
	resp, httpResp, err := p.toolboxClient.ProcessAPI.GetPtySession(ctx, sessionID).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	return &types.PtySessionInfo{
		ID:   resp.GetId(),
		Rows: int(resp.GetRows()),
		Cols: int(resp.GetCols()),
	}, nil
}

// KillPtySession terminates a PTY session
func (p *ProcessService) KillPtySession(ctx context.Context, sessionID string) error {

	_, httpResp, err := p.toolboxClient.ProcessAPI.DeletePtySession(ctx, sessionID).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// ResizePtySession resizes a PTY terminal
func (p *ProcessService) ResizePtySession(ctx context.Context, sessionID string, ptySize types.PtySize) (*types.PtySessionInfo, error) {
	req := toolbox.NewPtyResizeRequest(int32(ptySize.Cols), int32(ptySize.Rows))
	resp, httpResp, err := p.toolboxClient.ProcessAPI.ResizePtySession(ctx, sessionID).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	return &types.PtySessionInfo{
		ID:   resp.GetId(),
		Rows: int(resp.GetRows()),
		Cols: int(resp.GetCols()),
	}, nil
}

// ConnectPty connects to an existing PTY session and returns a handle for interactive use.
// Use handle.DataChan() to read output from the PTY.
func (p *ProcessService) ConnectPty(ctx context.Context, sessionID string) (*PtyHandle, error) {
	// Convert HTTP URL to WebSocket URL
	httpURL := p.toolboxClient.GetConfig().Servers[0].URL
	wsURL := common.ConvertToWebSocketURL(httpURL)

	// Get authentication headers from the toolbox client configuration
	headers := make(map[string][]string)
	cfg := p.toolboxClient.GetConfig()
	for key, value := range cfg.DefaultHeader {
		headers[key] = []string{value}
	}

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, fmt.Sprintf("%s/process/pty/%s/connect", wsURL, sessionID), headers)
	if err != nil {
		return nil, errors.NewDaytonaError(fmt.Sprintf("Failed to connect to PTY: %v", err), 0, nil)
	}

	// Create resize handler
	resizeHandler := func(ctx context.Context, cols, rows int) (*types.PtySessionInfo, error) {
		return p.ResizePtySession(ctx, sessionID, types.PtySize{Cols: cols, Rows: rows})
	}

	// Create kill handler
	killHandler := func(ctx context.Context) error {
		return p.KillPtySession(ctx, sessionID)
	}

	// Create and return the handle
	handle := newPtyHandle(conn, sessionID, resizeHandler, killHandler)

	return handle, nil
}

// PtyOptions holds optional parameters for CreatePty
type PtyOptions struct {
	ptySize *types.PtySize
	env     map[string]string
}

// PtyOption is a functional option for configuring CreatePty
type PtyOption func(*PtyOptions)

// WithCreatePtySize sets the PTY terminal size
func WithCreatePtySize(ptySize types.PtySize) PtyOption {
	return func(opts *PtyOptions) {
		opts.ptySize = &ptySize
	}
}

// WithCreatePtyEnv sets environment variables for the PTY session
func WithCreatePtyEnv(env map[string]string) PtyOption {
	return func(opts *PtyOptions) {
		opts.env = env
	}
}

// CreatePty creates a new PTY session and connects to it.
// This is a convenience method that combines CreatePtySession and ConnectPty.
// Use handle.DataChan() to read output from the PTY.
func (p *ProcessService) CreatePty(ctx context.Context, id string, options ...PtyOption) (*PtyHandle, error) {
	// Apply options
	opts := &PtyOptions{}
	for _, opt := range options {
		opt(opts)
	}

	// Convert to CreatePtySession options
	sessionOpts := []PtySessionOption{}
	if opts.ptySize != nil {
		sessionOpts = append(sessionOpts, WithSize(*opts.ptySize))
	}
	if opts.env != nil {
		sessionOpts = append(sessionOpts, WithPtyEnv(opts.env))
	}

	// Create the PTY session
	_, err := p.CreatePtySession(ctx, id, sessionOpts...)
	if err != nil {
		return nil, err
	}

	// Connect to the session
	return p.ConnectPty(ctx, id)
}
