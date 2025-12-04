// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"context"
	"strings"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/errors"
	"github.com/daytonaio/daytona/libs/sdk-go/pkg/types"
	"github.com/daytonaio/daytona/libs/toolbox-api-go"
)

// LspServerService provides Language Server Protocol operations for a sandbox
type LspServerService struct {
	toolboxClient *toolbox.APIClient
	languageID    types.LspLanguageID
	projectPath   string
}

// NewLspServerService creates a new LspServerService
func NewLspServerService(toolboxClient *toolbox.APIClient, languageID types.LspLanguageID, projectPath string) *LspServerService {
	return &LspServerService{
		toolboxClient: toolboxClient,
		languageID:    languageID,
		projectPath:   projectPath,
	}
}

// Start starts the language server
func (l *LspServerService) Start(ctx context.Context) error {
	req := toolbox.NewLspServerRequest(string(l.languageID), l.projectPath)
	httpResp, err := l.toolboxClient.LspAPI.Start(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// Stop stops the language server
func (l *LspServerService) Stop(ctx context.Context) error {
	req := toolbox.NewLspServerRequest(string(l.languageID), l.projectPath)
	httpResp, err := l.toolboxClient.LspAPI.Stop(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// DidOpen notifies that a file was opened
func (l *LspServerService) DidOpen(ctx context.Context, path string) error {
	uri := path
	if !strings.HasPrefix(uri, "file://") {
		uri = "file://" + uri
	}

	req := toolbox.NewLspDocumentRequest(string(l.languageID), l.projectPath, uri)
	httpResp, err := l.toolboxClient.LspAPI.DidOpen(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// DidClose notifies that a file was closed
func (l *LspServerService) DidClose(ctx context.Context, path string) error {
	uri := path
	if !strings.HasPrefix(uri, "file://") {
		uri = "file://" + uri
	}

	req := toolbox.NewLspDocumentRequest(string(l.languageID), l.projectPath, uri)
	httpResp, err := l.toolboxClient.LspAPI.DidClose(ctx).Request(*req).Execute()
	if err != nil {
		return errors.ConvertToolboxError(err, httpResp)
	}

	return nil
}

// DocumentSymbols gets symbols in a document
func (l *LspServerService) DocumentSymbols(ctx context.Context, path string) ([]any, error) {
	uri := path
	if !strings.HasPrefix(uri, "file://") {
		uri = "file://" + uri
	}

	symbols, httpResp, err := l.toolboxClient.LspAPI.DocumentSymbols(ctx).
		LanguageId(string(l.languageID)).
		PathToProject(l.projectPath).
		Uri(uri).
		Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to []any for backward compatibility
	result := make([]any, len(symbols))
	for i, symbol := range symbols {
		result[i] = symbol
	}
	return result, nil
}

// TODO: why is this not working?
// SandboxSymbols searches workspace symbols
func (l *LspServerService) SandboxSymbols(ctx context.Context, query string) ([]any, error) {
	symbols, httpResp, err := l.toolboxClient.LspAPI.WorkspaceSymbols(ctx).
		LanguageId(string(l.languageID)).
		PathToProject(l.projectPath).
		Query(query).
		Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Convert to []any for backward compatibility
	result := make([]any, len(symbols))
	for i, symbol := range symbols {
		result[i] = symbol
	}
	return result, nil
}

// Completions gets code completions
func (l *LspServerService) Completions(ctx context.Context, path string, position types.Position) (any, error) {
	uri := path
	if !strings.HasPrefix(uri, "file://") {
		uri = "file://" + uri
	}

	// Create LSP position
	lspPos := toolbox.NewLspPosition(int32(position.Line), int32(position.Character))

	req := toolbox.NewLspCompletionParams(string(l.languageID), l.projectPath, *lspPos, uri)

	completions, httpResp, err := l.toolboxClient.LspAPI.Completions(ctx).Request(*req).Execute()
	if err != nil {
		return nil, errors.ConvertToolboxError(err, httpResp)
	}

	// Return as any for backward compatibility
	return completions, nil
}
