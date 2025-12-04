// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"context"
	"time"

	apiclient "github.com/daytonaio/daytona/libs/api-client-go"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/errors"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
)

// VolumeService provides volume management operations
type VolumeService struct {
	client *Client
}

// Creates a new VolumeService
func NewVolumeService(client *Client) *VolumeService {
	return &VolumeService{
		client: client,
	}
}

// List lists all volumes
func (v *VolumeService) List(ctx context.Context) ([]*types.Volume, error) {
	authCtx := v.client.getAuthContext(ctx)
	volumeDtos, httpResp, err := v.client.apiClient.VolumesAPI.ListVolumes(authCtx).Execute()
	if err != nil {
		return nil, errors.ConvertAPIError(err, httpResp)
	}

	// Convert VolumeDto to types.Volume
	volumes := make([]*types.Volume, len(volumeDtos))
	for i, dto := range volumeDtos {
		volumes[i] = volumeDtoToVolume(&dto)
	}

	return volumes, nil
}

// Get gets a volume by name
func (v *VolumeService) Get(ctx context.Context, name string) (*types.Volume, error) {
	authCtx := v.client.getAuthContext(ctx)
	volumeDto, httpResp, err := v.client.apiClient.VolumesAPI.GetVolumeByName(authCtx, name).Execute()
	if err != nil {
		return nil, errors.ConvertAPIError(err, httpResp)
	}

	return volumeDtoToVolume(volumeDto), nil
}

// Create creates a new volume
func (v *VolumeService) Create(ctx context.Context, name string) (*types.Volume, error) {
	authCtx := v.client.getAuthContext(ctx)

	req := apiclient.NewCreateVolume(name)
	volumeDto, httpResp, err := v.client.apiClient.VolumesAPI.CreateVolume(authCtx).CreateVolume(*req).Execute()
	if err != nil {
		return nil, errors.ConvertAPIError(err, httpResp)
	}

	return volumeDtoToVolume(volumeDto), nil
}

// Delete deletes a volume
func (v *VolumeService) Delete(ctx context.Context, volume *types.Volume) error {
	authCtx := v.client.getAuthContext(ctx)
	httpResp, err := v.client.apiClient.VolumesAPI.DeleteVolume(authCtx, volume.ID).Execute()
	if err != nil {
		return errors.ConvertAPIError(err, httpResp)
	}

	return nil
}

// WaitForReady waits for a volume to reach the "ready" state
func (v *VolumeService) WaitForReady(ctx context.Context, volume *types.Volume, timeout time.Duration) (*types.Volume, error) {
	deadline := time.Now().Add(timeout)

	for {
		// Check if context is done
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Check timeout
		if time.Now().After(deadline) {
			return nil, errors.NewDaytonaTimeoutError("volume did not become ready within timeout")
		}

		// Get current volume state
		currentVolume, err := v.Get(ctx, volume.Name)
		if err != nil {
			return nil, err
		}

		// Check if volume is ready
		if currentVolume.State == "ready" {
			return currentVolume, nil
		}

		// Check if volume is in error state
		if currentVolume.State == "error" {
			errMsg := "volume creation failed"
			if currentVolume.ErrorReason != nil {
				errMsg = *currentVolume.ErrorReason
			}
			return nil, errors.NewDaytonaError(errMsg, 0, nil)
		}

		// Wait before polling again
		time.Sleep(1 * time.Second)
	}
}

// volumeDtoToVolume converts api-client VolumeDto to SDK types.Volume
func volumeDtoToVolume(dto *apiclient.VolumeDto) *types.Volume {
	// Parse timestamps
	createdAt, _ := time.Parse(time.RFC3339, dto.GetCreatedAt())
	updatedAt, _ := time.Parse(time.RFC3339, dto.GetUpdatedAt())

	volume := &types.Volume{
		ID:             dto.GetId(),
		Name:           dto.GetName(),
		OrganizationID: dto.GetOrganizationId(),
		State:          string(dto.GetState()), // Convert VolumeState enum to string
		CreatedAt:      createdAt,
		UpdatedAt:      updatedAt,
	}

	// Handle nullable LastUsedAt
	if dto.HasLastUsedAt() {
		lastUsedAt, _ := time.Parse(time.RFC3339, dto.GetLastUsedAt())
		volume.LastUsedAt = lastUsedAt
	}

	// Handle nullable ErrorReason
	if dto.ErrorReason.IsSet() {
		volume.ErrorReason = dto.ErrorReason.Get()
	}

	return volume
}
