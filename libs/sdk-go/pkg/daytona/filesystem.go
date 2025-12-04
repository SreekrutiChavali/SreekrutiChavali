// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/errors"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
	"github.com/daytonaio/daytona/libs/toolbox-api-go"
)

// FileSystemService provides file system operations for a sandbox
type FileSystemService struct {
	toolboxClient *toolbox.APIClient
}

// NewFileSystemService creates a new FileSystemService
func NewFileSystemService(toolboxClient *toolbox.APIClient) *FileSystemService {
	return &FileSystemService{
		toolboxClient: toolboxClient,
	}
}

// CreateFolderOption is a functional option for configuring CreateFolder
type CreateFolderOption func(*CreateFolderOptions)

// CreateFolderOptions holds optional parameters for CreateFolder
type CreateFolderOptions struct {
	mode *string
}

// WithMode sets the file mode/permissions
func WithMode(mode string) CreateFolderOption {
	return func(opts *CreateFolderOptions) {
		opts.mode = &mode
	}
}

// CreateFolder creates a directory
func (f *FileSystemService) CreateFolder(ctx context.Context, path string, options ...CreateFolderOption) error {
	// Apply options
	opts := &CreateFolderOptions{}
	for _, opt := range options {
		opt(opts)
	}

	req := f.toolboxClient.FileSystemAPI.CreateFolder(ctx).Path(path)
	if opts.mode != nil {
		req = req.Mode(*opts.mode)
	} else {
		req = req.Mode("0755")
	}

	httpResp, err := req.Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// ListFiles lists files in a directory
func (f *FileSystemService) ListFiles(ctx context.Context, path string) ([]*types.FileInfo, error) {
	files, httpResp, err := f.toolboxClient.FileSystemAPI.ListFiles(ctx).Path(path).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert toolbox.FileInfo to types.FileInfo
	result := make([]*types.FileInfo, len(files))
	for i, file := range files {
		modTime, _ := time.Parse(time.RFC3339, file.GetModTime())
		result[i] = &types.FileInfo{
			Name:         file.GetName(),
			Size:         int64(file.GetSize()),
			Mode:         file.GetMode(),
			ModifiedTime: modTime,
			IsDirectory:  file.GetIsDir(),
		}
	}

	return result, nil
}

// GetFileInfo gets file metadata
func (f *FileSystemService) GetFileInfo(ctx context.Context, path string) (*types.FileInfo, error) {
	fileInfo, httpResp, err := f.toolboxClient.FileSystemAPI.GetFileInfo(ctx).Path(path).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	modTime, _ := time.Parse(time.RFC3339, fileInfo.GetModTime())
	return &types.FileInfo{
		Name:         fileInfo.GetName(),
		Size:         int64(fileInfo.GetSize()),
		Mode:         fileInfo.GetMode(),
		ModifiedTime: modTime,
		IsDirectory:  fileInfo.GetIsDir(),
	}, nil
}

// DeleteFile deletes a file or directory
func (f *FileSystemService) DeleteFile(ctx context.Context, path string, recursive bool) error {
	httpResp, err := f.toolboxClient.FileSystemAPI.DeleteFile(ctx).Path(path).Recursive(recursive).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// DownloadFile downloads a file from the sandbox
func (f *FileSystemService) DownloadFile(ctx context.Context, remotePath string, localPath *string) ([]byte, error) {
	file, httpResp, err := f.toolboxClient.FileSystemAPI.DownloadFile(ctx).Path(remotePath).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, errors.NewDaytonaError("Failed to read file", 0, nil)
	}

	if localPath != nil {
		if err := os.WriteFile(*localPath, data, 0644); err != nil {
			return nil, errors.NewDaytonaError(fmt.Sprintf("Failed to write file: %v", err), 0, nil)
		}
	}

	return data, nil
}

// UploadFile uploads a file to the sandbox
func (f *FileSystemService) UploadFile(ctx context.Context, source any, destination string) error {
	var data []byte
	var err error

	switch src := source.(type) {
	case []byte:
		data = src
	case string:
		data, err = os.ReadFile(src)
		if err != nil {
			return errors.NewDaytonaError(fmt.Sprintf("Failed to read file: %v", err), 0, nil)
		}
	default:
		return errors.NewDaytonaError("Invalid source type", 0, nil)
	}

	// Create a temporary file for the toolbox API
	tmpFile, err := os.CreateTemp("", "daytona-upload-*")
	if err != nil {
		return errors.NewDaytonaError(fmt.Sprintf("Failed to create temp file: %v", err), 0, nil)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.Write(data); err != nil {
		return errors.NewDaytonaError(fmt.Sprintf("Failed to write temp file: %v", err), 0, nil)
	}

	// Seek to the beginning for reading
	if _, err := tmpFile.Seek(0, 0); err != nil {
		return errors.NewDaytonaError(fmt.Sprintf("Failed to seek temp file: %v", err), 0, nil)
	}

	_, httpResp, err := f.toolboxClient.FileSystemAPI.UploadFile(ctx).Path(destination).File(tmpFile).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// MoveFiles moves or renames files
func (f *FileSystemService) MoveFiles(ctx context.Context, source, destination string) error {
	httpResp, err := f.toolboxClient.FileSystemAPI.MoveFile(ctx).Source(source).Destination(destination).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// SearchFiles searches for files matching a pattern
func (f *FileSystemService) SearchFiles(ctx context.Context, path, pattern string) (any, error) {
	resp, httpResp, err := f.toolboxClient.FileSystemAPI.SearchFiles(ctx).Path(path).Pattern(pattern).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to map for backward compatibility
	result := map[string]any{
		"files": resp.GetFiles(),
	}

	return result, nil
}

// FindFiles finds files matching a pattern
func (f *FileSystemService) FindFiles(ctx context.Context, path, pattern string) (any, error) {
	matches, httpResp, err := f.toolboxClient.FileSystemAPI.FindInFiles(ctx).Path(path).Pattern(pattern).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to generic format for backward compatibility
	result := make([]map[string]any, len(matches))
	for i, match := range matches {
		result[i] = map[string]any{
			"file":    match.GetFile(),
			"line":    match.GetLine(),
			"content": match.GetContent(),
		}
	}

	return result, nil
}

// ReplaceInFiles replaces text in files
func (f *FileSystemService) ReplaceInFiles(ctx context.Context, files []string, pattern, newValue string) (any, error) {
	req := toolbox.NewReplaceRequest(files, newValue, pattern)
	results, httpResp, err := f.toolboxClient.FileSystemAPI.ReplaceInFiles(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to generic format for backward compatibility
	resultList := make([]map[string]any, len(results))
	for i, result := range results {
		entry := map[string]any{
			"file":    result.GetFile(),
			"success": result.GetSuccess(),
		}
		if result.Error != nil {
			entry["error"] = result.GetError()
		}
		resultList[i] = entry
	}

	return resultList, nil
}

// SetFilePermissionsOption is a functional option for configuring SetFilePermissions
type SetFilePermissionsOption func(*SetFilePermissionsOptions)

// SetFilePermissionsOptions holds optional parameters for SetFilePermissions
type SetFilePermissionsOptions struct {
	mode  *string
	owner *string
	group *string
}

// WithPermissionMode sets the file mode/permissions
func WithPermissionMode(mode string) SetFilePermissionsOption {
	return func(opts *SetFilePermissionsOptions) {
		opts.mode = &mode
	}
}

// WithOwner sets the file owner
func WithOwner(owner string) SetFilePermissionsOption {
	return func(opts *SetFilePermissionsOptions) {
		opts.owner = &owner
	}
}

// WithGroup sets the file group
func WithGroup(group string) SetFilePermissionsOption {
	return func(opts *SetFilePermissionsOptions) {
		opts.group = &group
	}
}

// SetFilePermissions sets file permissions
func (f *FileSystemService) SetFilePermissions(ctx context.Context, path string, options ...SetFilePermissionsOption) error {
	// Apply options
	opts := &SetFilePermissionsOptions{}
	for _, opt := range options {
		opt(opts)
	}

	req := f.toolboxClient.FileSystemAPI.SetFilePermissions(ctx).Path(path)
	if opts.mode != nil {
		req = req.Mode(*opts.mode)
	}
	if opts.owner != nil {
		req = req.Owner(*opts.owner)
	}
	if opts.group != nil {
		req = req.Group(*opts.group)
	}

	httpResp, err := req.Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}
