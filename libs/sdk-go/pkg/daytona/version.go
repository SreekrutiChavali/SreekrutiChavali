// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var version string

// Version returns the SDK version
var Version = strings.TrimSpace(version)
