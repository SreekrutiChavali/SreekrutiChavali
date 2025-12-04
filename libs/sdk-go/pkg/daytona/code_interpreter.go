// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/errors"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
	"github.com/daytonaio/daytona/libs/toolbox-api-go"
	"github.com/gorilla/websocket"
)

// CodeInterpreterService provides code interpreter operations for a sandbox
type CodeInterpreterService struct {
	toolboxClient *toolbox.APIClient
}

// NewCodeInterpreterService creates a new CodeInterpreterService
func NewCodeInterpreterService(toolboxClient *toolbox.APIClient) *CodeInterpreterService {
	return &CodeInterpreterService{
		toolboxClient: toolboxClient,
	}
}

// OutputChannels provides channels for streaming execution output
type OutputChannels struct {
	Stdout <-chan *types.OutputMessage
	Stderr <-chan *types.OutputMessage
	Errors <-chan *types.ExecutionError
	Done   <-chan *types.ExecutionResult
}

// RunCodeOptions holds optional parameters for RunCode
type RunCodeOptions struct {
	contextID string
	env       map[string]string
	timeout   *time.Duration
}

// RunCodeOption is a functional option for configuring RunCode
type RunCodeOption func(*RunCodeOptions)

// WithCustomContext sets the interpreter context ID to use
func WithCustomContext(contextID string) RunCodeOption {
	return func(opts *RunCodeOptions) {
		opts.contextID = contextID
	}
}

// WithEnv sets environment variables for code execution
func WithEnv(env map[string]string) RunCodeOption {
	return func(opts *RunCodeOptions) {
		opts.env = env
	}
}

// WithInterpreterTimeout sets execution timeout
func WithInterpreterTimeout(timeout time.Duration) RunCodeOption {
	return func(opts *RunCodeOptions) {
		opts.timeout = &timeout
	}
}

// RunCode executes Python code in an isolated context via WebSocket
// Returns channels for streaming output and a Done channel that receives the final result
func (c *CodeInterpreterService) RunCode(ctx context.Context, code string, options ...RunCodeOption) (*OutputChannels, error) {
	// Apply options
	opts := &RunCodeOptions{}
	for _, opt := range options {
		opt(opts)
	}

	// Extract values from options
	contextID := opts.contextID
	env := opts.env
	timeout := opts.timeout

	// Create channels for output streaming
	stdoutChan := make(chan *types.OutputMessage, 10)
	stderrChan := make(chan *types.OutputMessage, 10)
	errorChan := make(chan *types.ExecutionError, 10)
	doneChan := make(chan *types.ExecutionResult, 1)

	channels := &OutputChannels{
		Stdout: stdoutChan,
		Stderr: stderrChan,
		Errors: errorChan,
		Done:   doneChan,
	}

	// Start goroutine to handle WebSocket communication
	go func() {
		defer close(stdoutChan)
		defer close(stderrChan)
		defer close(errorChan)
		defer close(doneChan)

		// Build WebSocket URL
		baseURL := c.toolboxClient.GetConfig().Servers[0].URL
		wsURL, err := c.buildWebSocketURL(baseURL, "/process/interpreter/execute")
		if err != nil {
			doneChan <- &types.ExecutionResult{
				Error: &types.ExecutionError{
					Name:  "ConnectionError",
					Value: err.Error(),
				},
			}
			return
		}

		// Create WebSocket connection
		headers := c.buildHeaders(c.toolboxClient)
		conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, headers)
		if err != nil {
			doneChan <- &types.ExecutionResult{
				Error: &types.ExecutionError{
					Name:  "ConnectionError",
					Value: fmt.Sprintf("Failed to connect to WebSocket: %v", err),
				},
			}
			return
		}
		defer conn.Close()

		// Send execute request
		executeReq := map[string]interface{}{
			"code": code,
		}
		if contextID != "" {
			executeReq["contextId"] = contextID
		}
		if env != nil {
			executeReq["envs"] = env
		}
		if timeout != nil {
			timeoutInt64 := int64(timeout.Seconds())
			executeReq["timeout"] = &timeoutInt64
		}

		if err := conn.WriteJSON(executeReq); err != nil {
			doneChan <- &types.ExecutionResult{
				Error: &types.ExecutionError{
					Name:  "ConnectionError",
					Value: fmt.Sprintf("Failed to send execute request: %v", err),
				},
			}
			return
		}

		// Read output messages from WebSocket
		result := &types.ExecutionResult{}
		var stdout, stderr strings.Builder

		for {
			var msg types.OutputMessage
			err := conn.ReadJSON(&msg)
			if err != nil {
				// Check if it's a normal WebSocket close
				if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					break
				}
				// Check for custom timeout close code (4001)
				if websocket.IsCloseError(err, 4001) {
					result.Error = &types.ExecutionError{
						Name:  "TimeoutError",
						Value: "Execution timed out",
					}
					break
				}
				result.Error = &types.ExecutionError{
					Name:  "ConnectionError",
					Value: fmt.Sprintf("Failed to read message: %v", err),
				}
				break
			}

			// Send to channels based on message type
			switch msg.Type {
			case "stdout":
				stdoutChan <- &msg
				stdout.WriteString(msg.Text)

			case "stderr":
				stderrChan <- &msg
				stderr.WriteString(msg.Text)

			case "error":
				execError := &types.ExecutionError{
					Name:  msg.Name,
					Value: msg.Value,
				}
				if msg.Traceback != "" {
					execError.Traceback = &msg.Traceback
				}
				errorChan <- execError
				result.Error = execError
			}
		}

		result.Stdout = stdout.String()
		result.Stderr = stderr.String()

		doneChan <- result
	}()

	return channels, nil
}

// buildWebSocketURL converts an HTTP(S) URL to a WebSocket URL
func (c *CodeInterpreterService) buildWebSocketURL(baseURL, path string) (string, error) {
	u, err := url.Parse(baseURL + path)
	if err != nil {
		return "", err
	}

	// Convert http/https to ws/wss
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	default:
		return "", errors.NewDaytonaError(fmt.Sprintf("Unsupported scheme: %s", u.Scheme), 0, nil)
	}

	return u.String(), nil
}

// buildHeaders builds HTTP headers for the WebSocket connection
func (c *CodeInterpreterService) buildHeaders(toolboxClient *toolbox.APIClient) map[string][]string {
	headers := make(map[string][]string)

	// Copy default headers from toolbox client config
	for key, value := range toolboxClient.GetConfig().DefaultHeader {
		headers[key] = []string{value}
	}

	return headers
}

// CreateContext creates an isolated execution context
func (c *CodeInterpreterService) CreateContext(ctx context.Context, cwd *string) (map[string]any, error) {
	req := toolbox.NewCreateContextRequest()
	if cwd != nil {
		req.SetCwd(*cwd)
	}

	context, httpResp, err := c.toolboxClient.InterpreterAPI.CreateInterpreterContext(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	return map[string]any{
		"id":        context.GetId(),
		"cwd":       context.GetCwd(),
		"language":  context.GetLanguage(),
		"active":    context.GetActive(),
		"createdAt": context.GetCreatedAt(),
	}, nil
}

// ListContexts lists all non-default contexts
func (c *CodeInterpreterService) ListContexts(ctx context.Context) ([]map[string]any, error) {
	resp, httpResp, err := c.toolboxClient.InterpreterAPI.ListInterpreterContexts(ctx).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map array for backward compatibility
	contexts := resp.GetContexts()
	result := make([]map[string]any, len(contexts))
	for i, context := range contexts {
		result[i] = map[string]any{
			"id":        context.GetId(),
			"cwd":       context.GetCwd(),
			"language":  context.GetLanguage(),
			"active":    context.GetActive(),
			"createdAt": context.GetCreatedAt(),
		}
	}

	return result, nil
}

// DeleteContext deletes an execution context
func (c *CodeInterpreterService) DeleteContext(ctx context.Context, contextID string) error {
	_, httpResp, err := c.toolboxClient.InterpreterAPI.DeleteInterpreterContext(ctx, contextID).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}
