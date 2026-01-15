// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	apiclient "github.com/daytonaio/daytona/libs/api-client-go"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
)

// SnapshotService provides snapshot management operations
type SnapshotService struct {
	client *Client
}

// NewSnapshotService creates a new SnapshotService
func NewSnapshotService(client *Client) *SnapshotService {
	return &SnapshotService{
		client: client,
	}
}

// List lists snapshots with optional pagination
func (s *SnapshotService) List(ctx context.Context, page *int, limit *int) (*types.PaginatedSnapshots, error) {
	req := s.client.apiClient.SnapshotsAPI.GetAllSnapshots(s.client.getAuthContext(ctx))

	if page != nil {
		req = req.Page(float32(*page))
	}
	if limit != nil {
		req = req.Limit(float32(*limit))
	}

	result, httpResp, err := req.Execute()
	if err != nil {
		return nil, s.client.handleAPIError(err, httpResp)
	}

	// Map API response to SDK types
	snapshots := make([]*types.Snapshot, len(result.Items))
	for i, item := range result.Items {
		snapshots[i] = mapSnapshotFromAPI(&item)
	}

	return &types.PaginatedSnapshots{
		Items:      snapshots,
		Total:      int(result.GetTotal()),
		Page:       int(result.GetPage()),
		TotalPages: int(result.GetTotalPages()),
	}, nil
}

// Get gets a snapshot by name or ID
func (s *SnapshotService) Get(ctx context.Context, nameOrID string) (*types.Snapshot, error) {
	result, httpResp, err := s.client.apiClient.SnapshotsAPI.GetSnapshot(
		s.client.getAuthContext(ctx),
		nameOrID,
	).Execute()

	if err != nil {
		return nil, s.client.handleAPIError(err, httpResp)
	}

	return mapSnapshotFromAPI(result), nil
}

// Create creates a new snapshot from an image and returns a channel for streaming build logs
func (s *SnapshotService) Create(ctx context.Context, params *types.CreateSnapshotParams) (*types.Snapshot, <-chan string, error) {
	// Build create snapshot request
	req := s.client.apiClient.SnapshotsAPI.CreateSnapshot(s.client.getAuthContext(ctx))

	createReq := apiclient.CreateSnapshot{
		Name: params.Name,
	}

	// Handle image
	if imageStr, ok := params.Image.(string); ok {
		// When image is a string, use ImageName field (not BuildInfo)
		createReq.ImageName = &imageStr
	} else if img, ok := params.Image.(*Image); ok {
		// Process Image builder
		contextHashes, err := s.processImageContext(ctx, img)
		if err != nil {
			return nil, nil, err
		}

		dockerfileContent := img.Dockerfile()
		createReq.BuildInfo = &apiclient.CreateBuildInfo{
			DockerfileContent: dockerfileContent,
			ContextHashes:     contextHashes,
		}
	}

	// Handle resources
	if params.Resources != nil {
		if params.Resources.CPU > 0 {
			cpu := int32(params.Resources.CPU)
			createReq.Cpu = &cpu
		}
		if params.Resources.GPU > 0 {
			gpu := int32(params.Resources.GPU)
			createReq.Gpu = &gpu
		}
		if params.Resources.Memory > 0 {
			memory := int32(params.Resources.Memory)
			createReq.Memory = &memory
		}
		if params.Resources.Disk > 0 {
			disk := int32(params.Resources.Disk)
			createReq.Disk = &disk
		}
	}

	// Handle entrypoint
	if len(params.Entrypoint) > 0 {
		createReq.Entrypoint = params.Entrypoint
	}

	result, httpResp, err := req.CreateSnapshot(createReq).Execute()
	if err != nil {
		return nil, nil, s.client.handleAPIError(err, httpResp)
	}

	// Create a buffered channel for log streaming
	logChan := make(chan string, 100)

	// Start log streaming in a background goroutine
	go func() {
		defer close(logChan)
		if err := s.streamSnapshotBuildLogs(ctx, result, logChan); err != nil {
			// Send error as final log message
			select {
			case logChan <- fmt.Sprintf("Error: %v", err):
			case <-ctx.Done():
			}
		}
	}()

	return mapSnapshotFromAPI(result), logChan, nil
}

// processImageContext processes image contexts and uploads them to object storage
func (s *SnapshotService) processImageContext(ctx context.Context, image *Image) ([]string, error) {
	contexts := image.Contexts()
	if len(contexts) == 0 {
		return []string{}, nil
	}

	// Get push access credentials
	creds, err := s.client.getPushAccessCredentials(ctx)
	if err != nil {
		return nil, err
	}

	// Create object storage client
	objStorage := NewObjectStorage(objectStorageConfig{
		EndpointURL:     creds.StorageURL,
		AccessKeyID:     creds.AccessKey,
		SecretAccessKey: creds.Secret,
		SessionToken:    &creds.SessionToken,
		BucketName:      creds.Bucket,
	})

	// Upload each context
	contextHashes := make([]string, 0, len(contexts))
	for _, context := range contexts {
		hash, err := objStorage.Upload(ctx, context.SourcePath, creds.OrganizationID, context.ArchivePath)
		if err != nil {
			return nil, err
		}
		contextHashes = append(contextHashes, hash)
	}

	return contextHashes, nil
}

// Delete deletes a snapshot
func (s *SnapshotService) Delete(ctx context.Context, snapshot *types.Snapshot) error {
	httpResp, err := s.client.apiClient.SnapshotsAPI.RemoveSnapshot(
		s.client.getAuthContext(ctx),
		snapshot.ID,
	).Execute()

	if err != nil {
		return s.client.handleAPIError(err, httpResp)
	}

	return nil
}

// streamSnapshotBuildLogs streams build logs for a snapshot until it reaches a terminal state
func (s *SnapshotService) streamSnapshotBuildLogs(ctx context.Context, snapshot *apiclient.SnapshotDto, logChan chan<- string) error {
	terminalStates := map[apiclient.SnapshotState]bool{
		apiclient.SNAPSHOTSTATE_ACTIVE:       true,
		apiclient.SNAPSHOTSTATE_ERROR:        true,
		apiclient.SNAPSHOTSTATE_BUILD_FAILED: true,
	}

	// Send initial log message
	select {
	case logChan <- fmt.Sprintf("Creating snapshot %s (%s)", snapshot.GetName(), snapshot.GetState()):
	case <-ctx.Done():
		return ctx.Err()
	}

	// If already in terminal state, try to get any available build logs and return
	if terminalStates[snapshot.GetState()] {
		// Attempt to stream any logs that might be available
		err := s.streamLogsHTTP(ctx, snapshot.GetId(), logChan)
		if err != nil {
			return err
		}

		// Send final message
		if snapshot.GetState() == apiclient.SNAPSHOTSTATE_ACTIVE {
			select {
			case logChan <- fmt.Sprintf("Created snapshot %s (%s)", snapshot.GetName(), snapshot.GetState()):
			case <-ctx.Done():
			}
		}
		return nil
	}

	// Start log streaming in a goroutine if not in terminal state
	var wg sync.WaitGroup
	var streamErr error
	streamCtx, cancelStream := context.WithCancel(ctx)
	defer cancelStream()

	if !terminalStates[snapshot.GetState()] && snapshot.GetState() != apiclient.SNAPSHOTSTATE_PENDING {
		wg.Go(func() {
			streamErr = s.streamLogsHTTP(streamCtx, snapshot.GetId(), logChan)
		})
	}

	// Poll snapshot state until terminal state is reached
	previousState := snapshot.GetState()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for !terminalStates[snapshot.GetState()] {
		select {
		case <-ctx.Done():
			cancelStream()
			wg.Wait()
			return ctx.Err()
		case <-ticker.C:
			// Get updated snapshot state
			updatedSnapshot, httpResp, err := s.client.apiClient.SnapshotsAPI.GetSnapshot(
				s.client.getAuthContext(ctx),
				snapshot.GetId(),
			).Execute()
			if err != nil {
				cancelStream()
				wg.Wait()
				return s.client.handleAPIError(err, httpResp)
			}
			snapshot = updatedSnapshot

			// If state changed and we need to start log streaming
			if previousState != snapshot.GetState() {
				select {
				case logChan <- fmt.Sprintf("Creating snapshot %s (%s)", snapshot.GetName(), snapshot.GetState()):
				case <-ctx.Done():
					cancelStream()
					wg.Wait()
					return ctx.Err()
				}

				// Start log streaming if not already running and not in terminal state
				if previousState == apiclient.SNAPSHOTSTATE_PENDING &&
					!terminalStates[snapshot.GetState()] &&
					snapshot.GetState() != apiclient.SNAPSHOTSTATE_PENDING {
					wg.Go(func() {
						streamErr = s.streamLogsHTTP(streamCtx, snapshot.GetId(), logChan)
					})
				}
				previousState = snapshot.GetState()
			}
		}
	}

	// Cancel streaming and wait for goroutine to finish
	cancelStream()
	wg.Wait()

	// Send final log message
	if snapshot.GetState() == apiclient.SNAPSHOTSTATE_ACTIVE {
		select {
		case logChan <- fmt.Sprintf("Created snapshot %s (%s)", snapshot.GetName(), snapshot.GetState()):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// Check for streaming errors (ignore context cancellation as it's expected when stopping the stream)
	if streamErr != nil && !errors.Is(streamErr, context.Canceled) {
		return streamErr
	}

	// Check for build errors
	if snapshot.GetState() == apiclient.SNAPSHOTSTATE_ERROR || snapshot.GetState() == apiclient.SNAPSHOTSTATE_BUILD_FAILED {
		errorReason := "Unknown error"
		if reason, ok := snapshot.GetErrorReasonOk(); ok && reason != nil {
			errorReason = *reason
		}
		return fmt.Errorf("failed to create snapshot %s, reason: %s", snapshot.GetName(), errorReason)
	}

	return nil
}

// streamLogsHTTP streams logs from the snapshot build logs endpoint to a channel
func (s *SnapshotService) streamLogsHTTP(ctx context.Context, snapshotID string, logChan chan<- string) error {
	// Build the URL for the build logs endpoint
	cfg := s.client.apiClient.GetConfig()
	baseURL := cfg.Servers[0].URL
	url := fmt.Sprintf("%s/snapshots/%s/build-logs?follow=true", baseURL, snapshotID)

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication and headers
	token := s.client.apiKey
	if token == "" {
		token = s.client.jwtToken
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)

	// Add default headers from API client config
	for key, value := range cfg.DefaultHeader {
		httpReq.Header.Set(key, value)
	}

	// Add organization header if using JWT
	if s.client.jwtToken != "" && s.client.organizationID != "" {
		httpReq.Header.Set("X-Daytona-Organization-ID", s.client.organizationID)
	}

	// Execute the HTTP request
	resp, err := cfg.HTTPClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Stream the response line by line
	reader := bufio.NewReader(resp.Body)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					// End of stream
					if line != "" {
						select {
						case logChan <- strings.TrimRight(line, "\n\r"):
						case <-ctx.Done():
							return ctx.Err()
						}
					}
					return nil
				}
				return fmt.Errorf("failed to read log line: %w", err)
			}

			// Send log line to channel (remove trailing newline)
			if line != "" {
				select {
				case logChan <- strings.TrimRight(line, "\n\r"):
				case <-ctx.Done():
					return ctx.Err()
				}
			}
		}
	}
}

// mapSnapshotFromAPI converts API snapshot to SDK snapshot type
func mapSnapshotFromAPI(apiSnapshot *apiclient.SnapshotDto) *types.Snapshot {
	snapshot := &types.Snapshot{
		ID:         apiSnapshot.GetId(),
		General:    apiSnapshot.GetGeneral(),
		Name:       apiSnapshot.GetName(),
		State:      string(apiSnapshot.GetState()),
		Entrypoint: apiSnapshot.GetEntrypoint(),
		CPU:        int(apiSnapshot.GetCpu()),
		GPU:        int(apiSnapshot.GetGpu()),
		Memory:     int(apiSnapshot.GetMem()),
		Disk:       int(apiSnapshot.GetDisk()),
		CreatedAt:  apiSnapshot.GetCreatedAt(),
		UpdatedAt:  apiSnapshot.GetUpdatedAt(),
	}

	// Handle optional fields using the Ok variants
	if orgID, ok := apiSnapshot.GetOrganizationIdOk(); ok && orgID != nil {
		snapshot.OrganizationID = *orgID
	}

	if imageName, ok := apiSnapshot.GetImageNameOk(); ok && imageName != nil {
		snapshot.ImageName = *imageName
	}

	if size, ok := apiSnapshot.GetSizeOk(); ok && size != nil {
		sizeVal := float64(*size)
		snapshot.Size = &sizeVal
	}

	if errorReason, ok := apiSnapshot.GetErrorReasonOk(); ok && errorReason != nil {
		snapshot.ErrorReason = errorReason
	}

	if lastUsedAt, ok := apiSnapshot.GetLastUsedAtOk(); ok && lastUsedAt != nil {
		snapshot.LastUsedAt = lastUsedAt
	}

	return snapshot
}
