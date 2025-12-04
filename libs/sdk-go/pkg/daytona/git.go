// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"context"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/errors"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
	"github.com/daytonaio/daytona/libs/toolbox-api-go"
)

// GitService provides Git operations for a sandbox
type GitService struct {
	toolboxClient *toolbox.APIClient
}

// NewGitService creates a new GitService
func NewGitService(toolboxClient *toolbox.APIClient) *GitService {
	return &GitService{
		toolboxClient: toolboxClient,
	}
}

// CloneOptions holds optional parameters for Clone
type CloneOptions struct {
	branch   *string
	commitID *string
	username *string
	password *string
}

// CloneOption is a functional option for configuring Clone
type CloneOption func(*CloneOptions)

// WithBranch sets the branch to clone
func WithBranch(branch string) CloneOption {
	return func(opts *CloneOptions) {
		opts.branch = &branch
	}
}

// WithCommitID sets the specific commit ID to checkout after cloning
func WithCommitID(commitID string) CloneOption {
	return func(opts *CloneOptions) {
		opts.commitID = &commitID
	}
}

// WithUsername sets the username for authentication
func WithUsername(username string) CloneOption {
	return func(opts *CloneOptions) {
		opts.username = &username
	}
}

// WithPassword sets the password for authentication
func WithPassword(password string) CloneOption {
	return func(opts *CloneOptions) {
		opts.password = &password
	}
}

// Clone clones a Git repository
func (g *GitService) Clone(ctx context.Context, url, path string, options ...CloneOption) error {
	// Apply options
	opts := &CloneOptions{}
	for _, opt := range options {
		opt(opts)
	}

	req := toolbox.NewGitCloneRequest(path, url)
	if opts.branch != nil {
		req.SetBranch(*opts.branch)
	}
	if opts.commitID != nil {
		req.SetCommitId(*opts.commitID)
	}
	if opts.username != nil {
		req.SetUsername(*opts.username)
	}
	if opts.password != nil {
		req.SetPassword(*opts.password)
	}

	httpResp, err := g.toolboxClient.GitAPI.CloneRepository(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// Status gets the Git repository status
func (g *GitService) Status(ctx context.Context, path string) (*types.GitStatus, error) {
	status, httpResp, err := g.toolboxClient.GitAPI.GetStatus(ctx).Path(path).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert pointer values to direct values
	ahead := 0
	if status.Ahead != nil {
		ahead = int(*status.Ahead)
	}
	behind := 0
	if status.Behind != nil {
		behind = int(*status.Behind)
	}
	branchPublished := false
	if status.BranchPublished != nil {
		branchPublished = *status.BranchPublished
	}

	return &types.GitStatus{
		CurrentBranch:   status.GetCurrentBranch(),
		Ahead:           ahead,
		Behind:          behind,
		BranchPublished: branchPublished,
		FileStatus:      convertFileStatus(status.GetFileStatus()),
	}, nil
}

// Add stages files for commit
func (g *GitService) Add(ctx context.Context, path string, files []string) error {
	req := toolbox.NewGitAddRequest(files, path)
	httpResp, err := g.toolboxClient.GitAPI.AddFiles(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// CommitOptions holds optional parameters for Commit
type CommitOptions struct {
	allowEmpty *bool
}

// CommitOption is a functional option for configuring Commit
type CommitOption func(*CommitOptions)

// WithAllowEmpty sets whether to allow empty commits
func WithAllowEmpty(allowEmpty bool) CommitOption {
	return func(opts *CommitOptions) {
		opts.allowEmpty = &allowEmpty
	}
}

// Commit creates a Git commit
func (g *GitService) Commit(ctx context.Context, path, message, author, email string, options ...CommitOption) (*types.GitCommitResponse, error) {
	// Apply options
	opts := &CommitOptions{}
	for _, opt := range options {
		opt(opts)
	}

	req := toolbox.NewGitCommitRequest(author, email, message, path)
	if opts.allowEmpty != nil {
		req.SetAllowEmpty(*opts.allowEmpty)
	}

	result, httpResp, err := g.toolboxClient.GitAPI.CommitChanges(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	return &types.GitCommitResponse{
		SHA: result.GetHash(),
	}, nil
}

// Branches lists Git branches
func (g *GitService) Branches(ctx context.Context, path string) ([]string, error) {
	result, httpResp, err := g.toolboxClient.GitAPI.ListBranches(ctx).Path(path).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	return result.GetBranches(), nil
}

// Checkout checks out a branch or commit
func (g *GitService) Checkout(ctx context.Context, path, name string) error {
	req := toolbox.NewGitCheckoutRequest(name, path)
	httpResp, err := g.toolboxClient.GitAPI.CheckoutBranch(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// CreateBranch creates a new branch
func (g *GitService) CreateBranch(ctx context.Context, path, name string) error {
	req := toolbox.NewGitBranchRequest(name, path)
	httpResp, err := g.toolboxClient.GitAPI.CreateBranch(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// DeleteBranchOptions holds optional parameters for DeleteBranch
type DeleteBranchOptions struct {
	force *bool
}

// DeleteBranchOption is a functional option for configuring DeleteBranch
type DeleteBranchOption func(*DeleteBranchOptions)

// WithForce sets whether to force delete the branch
func WithForce(force bool) DeleteBranchOption {
	return func(opts *DeleteBranchOptions) {
		opts.force = &force
	}
}

// DeleteBranch deletes a branch
func (g *GitService) DeleteBranch(ctx context.Context, path, name string, options ...DeleteBranchOption) error {
	// Apply options
	opts := &DeleteBranchOptions{}
	for _, opt := range options {
		opt(opts)
	}

	// Note: force parameter not supported in current toolbox API
	req := toolbox.NewGitGitDeleteBranchRequest(name, path)
	httpResp, err := g.toolboxClient.GitAPI.DeleteBranch(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// PushOptions holds optional parameters for Push
type PushOptions struct {
	username *string
	password *string
}

// PushOption is a functional option for configuring Push
type PushOption func(*PushOptions)

// WithPushUsername sets the username for authentication
func WithPushUsername(username string) PushOption {
	return func(opts *PushOptions) {
		opts.username = &username
	}
}

// WithPushPassword sets the password for authentication
func WithPushPassword(password string) PushOption {
	return func(opts *PushOptions) {
		opts.password = &password
	}
}

// Push pushes changes to remote
func (g *GitService) Push(ctx context.Context, path string, options ...PushOption) error {
	// Apply options
	opts := &PushOptions{}
	for _, opt := range options {
		opt(opts)
	}

	req := toolbox.NewGitRepoRequest(path)
	if opts.username != nil {
		req.SetUsername(*opts.username)
	}
	if opts.password != nil {
		req.SetPassword(*opts.password)
	}

	httpResp, err := g.toolboxClient.GitAPI.PushChanges(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// PullOptions holds optional parameters for Pull
type PullOptions struct {
	username *string
	password *string
}

// PullOption is a functional option for configuring Pull
type PullOption func(*PullOptions)

// WithPullUsername sets the username for authentication
func WithPullUsername(username string) PullOption {
	return func(opts *PullOptions) {
		opts.username = &username
	}
}

// WithPullPassword sets the password for authentication
func WithPullPassword(password string) PullOption {
	return func(opts *PullOptions) {
		opts.password = &password
	}
}

// Pull pulls changes from remote
func (g *GitService) Pull(ctx context.Context, path string, options ...PullOption) error {
	// Apply options
	opts := &PullOptions{}
	for _, opt := range options {
		opt(opts)
	}

	req := toolbox.NewGitRepoRequest(path)
	if opts.username != nil {
		req.SetUsername(*opts.username)
	}
	if opts.password != nil {
		req.SetPassword(*opts.password)
	}

	httpResp, err := g.toolboxClient.GitAPI.PullChanges(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// convertFileStatus converts toolbox FileStatus to types FileStatus
func convertFileStatus(files []toolbox.FileStatus) []types.FileStatus {
	result := make([]types.FileStatus, len(files))
	for i, file := range files {
		// Convert Status enum to single-character code
		staging := statusToCode(file.GetStaging())
		worktree := statusToCode(file.GetWorktree())

		// Combine into traditional git status format (staging + worktree)
		statusStr := string(staging) + string(worktree)

		result[i] = types.FileStatus{
			Path:   file.GetName(),
			Status: statusStr,
		}
	}
	return result
}

// statusToCode converts toolbox Status enum to git status character
func statusToCode(status toolbox.Status) rune {
	switch status {
	case toolbox.Unmodified:
		return ' '
	case toolbox.Modified:
		return 'M'
	case toolbox.Added:
		return 'A'
	case toolbox.Deleted:
		return 'D'
	case toolbox.Renamed:
		return 'R'
	case toolbox.Copied:
		return 'C'
	case toolbox.Untracked:
		return '?'
	case toolbox.UpdatedButUnmerged:
		return 'U'
	default:
		return '?'
	}
}
