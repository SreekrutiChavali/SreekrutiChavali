// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"context"
	"fmt"
	"time"

	apiclient "github.com/daytonaio/daytona/libs/api-client-go"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/errors"
	"github.com/daytonaio/daytona/libs/toolbox-api-go"
)

// Daytona Sandbox
type Sandbox struct {
	client        *Client
	ID            string
	Name          string
	State         apiclient.SandboxState
	ToolboxClient *toolbox.APIClient

	// Auto-archive interval in minutes
	AutoArchiveInterval int
	// Auto-delete interval in minutes (negative value means disabled, 0 means delete immediately upon stopping)
	AutoDeleteInterval int
	// Whether to block all network access for the sandbox
	NetworkBlockAll bool
	// Comma-separated list of allowed CIDR network addresses for the sandbox
	NetworkAllowList *string

	FileSystem      *FileSystemService
	Git             *GitService
	Process         *ProcessService
	CodeInterpreter *CodeInterpreterService
	ComputerUse     *ComputerUseService
}

// PaginatedSandboxes represents a paginated list of sandboxes
type PaginatedSandboxes struct {
	Items      []*Sandbox
	Total      int
	Page       int
	TotalPages int
}

func NewSandbox(client *Client, toolboxClient *toolbox.APIClient, ID string, Name string, State apiclient.SandboxState, autoArchiveInterval int, autoDeleteInterval int, networkBlockAll bool, networkAllowList *string) *Sandbox {
	return &Sandbox{
		client:              client,
		ID:                  ID,
		Name:                Name,
		State:               State,
		AutoArchiveInterval: autoArchiveInterval,
		AutoDeleteInterval:  autoDeleteInterval,
		NetworkBlockAll:     networkBlockAll,
		NetworkAllowList:    networkAllowList,
		ToolboxClient:       toolboxClient,
		FileSystem:          NewFileSystemService(toolboxClient),
		Git:                 NewGitService(toolboxClient),
		Process:             NewProcessService(toolboxClient),
		CodeInterpreter:     NewCodeInterpreterService(toolboxClient),
		ComputerUse:         NewComputerUseService(toolboxClient),
	}
}

// RefreshData refreshes the sandbox data from the API
func (s *Sandbox) RefreshData(ctx context.Context) error {
	authCtx := s.client.getAuthContext(ctx)
	sandboxResp, httpResp, err := s.client.apiClient.SandboxAPI.GetSandbox(authCtx, s.ID).Execute()
	if err != nil {
		return errors.ConvertAPIError(err, httpResp)
	}

	// Update sandboxDTO for backward compatibility
	s.Name = sandboxResp.GetName()
	s.State = sandboxResp.GetState()

	// Update intervals
	if sandboxResp.AutoArchiveInterval != nil {
		s.AutoArchiveInterval = int(*sandboxResp.AutoArchiveInterval)
	}
	if sandboxResp.AutoDeleteInterval != nil {
		s.AutoDeleteInterval = int(*sandboxResp.AutoDeleteInterval)
	}

	// Update network settings
	s.NetworkBlockAll = sandboxResp.GetNetworkBlockAll()
	s.NetworkAllowList = sandboxResp.NetworkAllowList

	return nil
}

// GetUserHomeDir gets the user's home directory path
func (s *Sandbox) GetUserHomeDir(ctx context.Context) (string, error) {

	resp, httpResp, err := s.ToolboxClient.InfoAPI.GetUserHomeDir(ctx).Execute()
	if err != nil {
		return "", errors.ConvertToolboxError(err, httpResp)
	}

	return resp.GetDir(), nil
}

func (s *Sandbox) GetWorkingDir(ctx context.Context) (string, error) {
	resp, httpResp, err := s.ToolboxClient.InfoAPI.GetWorkDir(ctx).Execute()
	if err != nil {
		return "", errors.ConvertToolboxError(err, httpResp)
	}

	return resp.GetDir(), nil
}

func (s *Sandbox) Start(ctx context.Context) error {
	return s.StartWithTimeout(ctx, 60*time.Second)
}

func (s *Sandbox) StartWithTimeout(ctx context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		return errors.NewDaytonaError("Timeout must be non-negative", 0, nil)
	}

	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()

	authCtx := s.client.getAuthContext(ctx)
	_, httpResp, err := s.client.apiClient.SandboxAPI.StartSandbox(authCtx, s.ID).Execute()
	if err != nil {
		return errors.ConvertAPIError(err, httpResp)
	}

	return s.WaitForStart(ctx, timeout)
}

func (s *Sandbox) Stop(ctx context.Context) error {
	return s.StopWithTimeout(ctx, 60*time.Second)
}

func (s *Sandbox) StopWithTimeout(ctx context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		return errors.NewDaytonaError("Timeout must be non-negative", 0, nil)
	}

	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()

	authCtx := s.client.getAuthContext(ctx)
	_, httpResp, err := s.client.apiClient.SandboxAPI.StopSandbox(authCtx, s.ID).Execute()
	if err != nil {
		return errors.ConvertAPIError(err, httpResp)
	}

	return s.WaitForStop(ctx, timeout)
}

func (s *Sandbox) Delete(ctx context.Context) error {
	return s.DeleteWithTimeout(ctx, 60*time.Second)
}

func (s *Sandbox) DeleteWithTimeout(ctx context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		return errors.NewDaytonaError("Timeout must be non-negative", 0, nil)
	}

	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()

	authCtx := s.client.getAuthContext(ctx)
	_, httpResp, err := s.client.apiClient.SandboxAPI.DeleteSandbox(authCtx, s.ID).Execute()
	if err != nil {
		return errors.ConvertAPIError(err, httpResp)
	}

	return nil
}

// Archive archives the sandbox, making it inactive and preserving its state.
// When sandboxes are archived, the entire filesystem state is moved to cost-effective
// object storage, making it possible to keep sandboxes available for an extended period.
func (s *Sandbox) Archive(ctx context.Context) error {
	authCtx := s.client.getAuthContext(ctx)
	_, httpResp, err := s.client.apiClient.SandboxAPI.ArchiveSandbox(authCtx, s.ID).Execute()
	if err != nil {
		return errors.ConvertAPIError(err, httpResp)
	}

	return s.RefreshData(ctx)
}

// WaitForStart waits for the sandbox to start
func (s *Sandbox) WaitForStart(ctx context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		return errors.NewDaytonaError("Timeout must be non-negative", 0, nil)
	}

	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return errors.NewDaytonaTimeoutError(fmt.Sprintf("Sandbox did not start within %s", timeout))
		case <-ticker.C:
			if err := s.RefreshData(ctx); err != nil {
				return err
			}

			if s.State == apiclient.SANDBOXSTATE_STARTED {
				return nil
			}
			if s.State == apiclient.SANDBOXSTATE_ERROR || s.State == apiclient.SANDBOXSTATE_BUILD_FAILED {
				return errors.NewDaytonaError("Sandbox failed to start", 0, nil)
			}
		}
	}
}

// WaitForStop waits for the sandbox to stop
func (s *Sandbox) WaitForStop(ctx context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		return errors.NewDaytonaError("Timeout must be non-negative", 0, nil)
	}

	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return errors.NewDaytonaTimeoutError(fmt.Sprintf("Sandbox did not stop within %s", timeout))
		case <-ticker.C:
			if err := s.RefreshData(ctx); err != nil {
				return err
			}

			if s.State == apiclient.SANDBOXSTATE_STOPPED {
				return nil
			}
		}
	}
}

// SetLabels sets custom labels on the sandbox
func (s *Sandbox) SetLabels(ctx context.Context, labels map[string]string) error {
	sandboxLabels := apiclient.SandboxLabels{
		Labels: labels,
	}

	_, httpResp, err := s.client.apiClient.SandboxAPI.ReplaceLabels(
		s.client.getAuthContext(ctx),
		s.ID,
	).SandboxLabels(sandboxLabels).Execute()

	if err != nil {
		return s.client.handleAPIError(err, httpResp)
	}

	return s.RefreshData(ctx)
}

// GetPreviewLink gets a port preview URL
func (s *Sandbox) GetPreviewLink(ctx context.Context, port int) (string, error) {
	result, httpResp, err := s.client.apiClient.SandboxAPI.GetPortPreviewUrl(
		s.client.getAuthContext(ctx),
		s.ID,
		float32(port),
	).Execute()

	if err != nil {
		return "", s.client.handleAPIError(err, httpResp)
	}

	return result.GetUrl(), nil
}

// SetAutoArchiveInterval sets the auto-archive interval in minutes.
// The sandbox will be automatically archived after being stopped for this many minutes.
// Set to 0 to disable auto-archiving (never archive).
func (s *Sandbox) SetAutoArchiveInterval(ctx context.Context, intervalMinutes *int) error {
	if intervalMinutes == nil {
		return errors.NewDaytonaError("intervalMinutes cannot be nil", 0, nil)
	}

	_, httpResp, err := s.client.apiClient.SandboxAPI.SetAutoArchiveInterval(
		s.client.getAuthContext(ctx),
		s.ID,
		float32(*intervalMinutes),
	).Execute()

	if err != nil {
		return errors.ConvertAPIError(err, httpResp)
	}

	s.AutoArchiveInterval = *intervalMinutes
	return nil
}

// SetAutoDeleteInterval sets the auto-delete interval in minutes.
// The sandbox will be automatically deleted after being stopped for this many minutes.
// Set to -1 to disable auto-deletion.
// Set to 0 to delete immediately upon stopping.
func (s *Sandbox) SetAutoDeleteInterval(ctx context.Context, intervalMinutes *int) error {
	if intervalMinutes == nil {
		return errors.NewDaytonaError("intervalMinutes cannot be nil", 0, nil)
	}

	_, httpResp, err := s.client.apiClient.SandboxAPI.SetAutoDeleteInterval(
		s.client.getAuthContext(ctx),
		s.ID,
		float32(*intervalMinutes),
	).Execute()

	if err != nil {
		return errors.ConvertAPIError(err, httpResp)
	}

	s.AutoDeleteInterval = *intervalMinutes
	return nil
}
