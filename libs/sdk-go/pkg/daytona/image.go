// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package daytona

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Image represents a declarative image builder
type Image struct {
	instructions []string
	contexts     []ImageContext
}

// ImageContext represents build context files
type ImageContext struct {
	SourcePath  string
	ArchivePath string
}

// Base creates a new Image from a base image
func Base(baseImage string) *Image {
	return &Image{
		instructions: []string{fmt.Sprintf("FROM %s", baseImage)},
	}
}

// DebianSlim creates a Debian slim-based image
func DebianSlim(pythonVersion *string) *Image {
	version := "3.12"
	if pythonVersion != nil {
		version = *pythonVersion
	}
	return Base(fmt.Sprintf("python:%s-slim-bookworm", version))
}

// FromDockerfile creates an Image from a Dockerfile string
func FromDockerfile(dockerfile string) *Image {
	return &Image{
		instructions: strings.Split(dockerfile, "\n"),
	}
}



// PipInstallOptions holds optional parameters for pip install
type PipInstallOptions struct {
	findLinks      []string
	indexURL       string
	extraIndexURLs []string
	pre            bool
	extraOptions   string
}

// PipInstallOption is a functional option for PipInstall
type PipInstallOption func(*PipInstallOptions)

// WithFindLinks adds find-links URLs for pip install
func WithFindLinks(links ...string) PipInstallOption {
	return func(opts *PipInstallOptions) {
		opts.findLinks = append(opts.findLinks, links...)
	}
}

// WithIndexURL sets the index URL for pip install
func WithIndexURL(url string) PipInstallOption {
	return func(opts *PipInstallOptions) {
		opts.indexURL = url
	}
}

// WithExtraIndexURLs adds extra index URLs for pip install
func WithExtraIndexURLs(urls ...string) PipInstallOption {
	return func(opts *PipInstallOptions) {
		opts.extraIndexURLs = append(opts.extraIndexURLs, urls...)
	}
}

// WithPre enables installation of pre-release packages
func WithPre() PipInstallOption {
	return func(opts *PipInstallOptions) {
		opts.pre = true
	}
}

// WithExtraOptions adds extra command-line options for pip install
func WithExtraOptions(options string) PipInstallOption {
	return func(opts *PipInstallOptions) {
		opts.extraOptions = options
	}
}

// PipInstall installs Python packages with optional configuration
func (img *Image) PipInstall(packages []string, opts ...PipInstallOption) *Image {
	if len(packages) == 0 {
		return img
	}

	// Apply options
	options := &PipInstallOptions{}
	for _, opt := range opts {
		opt(options)
	}

	cmd := []string{"pip", "install"}

	if len(options.findLinks) > 0 {
		for _, link := range options.findLinks {
			cmd = append(cmd, "--find-links", link)
		}
	}
	if options.indexURL != "" {
		cmd = append(cmd, "--index-url", options.indexURL)
	}
	if len(options.extraIndexURLs) > 0 {
		for _, url := range options.extraIndexURLs {
			cmd = append(cmd, "--extra-index-url", url)
		}
	}
	if options.pre {
		cmd = append(cmd, "--pre")
	}
	if options.extraOptions != "" {
		cmd = append(cmd, options.extraOptions)
	}

	cmd = append(cmd, packages...)

	img.instructions = append(img.instructions, fmt.Sprintf("RUN %s", strings.Join(cmd, " ")))
	return img
}

// AptGet installs system packages
func (img *Image) AptGet(packages []string) *Image {
	if len(packages) == 0 {
		return img
	}

	cmd := fmt.Sprintf("apt-get update && apt-get install -y %s && rm -rf /var/lib/apt/lists/*", strings.Join(packages, " "))
	img.instructions = append(img.instructions, fmt.Sprintf("RUN %s", cmd))
	return img
}

// Run executes a shell command during build
func (img *Image) Run(command string) *Image {
	img.instructions = append(img.instructions, fmt.Sprintf("RUN %s", command))
	return img
}

// Env sets an environment variable
func (img *Image) Env(key, value string) *Image {
	img.instructions = append(img.instructions, fmt.Sprintf("ENV %s=%s", key, value))
	return img
}

// Workdir sets the working directory
func (img *Image) Workdir(path string) *Image {
	img.instructions = append(img.instructions, fmt.Sprintf("WORKDIR %s", path))
	return img
}

// Entrypoint sets the entrypoint
func (img *Image) Entrypoint(cmd []string) *Image {
	jsonCmd, _ := json.Marshal(cmd)
	img.instructions = append(img.instructions, fmt.Sprintf("ENTRYPOINT %s", jsonCmd))
	return img
}

// Cmd sets the default command
func (img *Image) Cmd(cmd []string) *Image {
	cmdStr := strings.Join(cmd, "\", \"")
	img.instructions = append(img.instructions, fmt.Sprintf("CMD [\"%s\"]", cmdStr))
	return img
}

// User sets the user
func (img *Image) User(username string) *Image {
	img.instructions = append(img.instructions, fmt.Sprintf("USER %s", username))
	return img
}

// Copy copies files into the image
func (img *Image) Copy(source, destination string) *Image {
	img.instructions = append(img.instructions, fmt.Sprintf("COPY %s %s", source, destination))
	return img
}

// Add adds files to the image
func (img *Image) Add(source, destination string) *Image {
	img.instructions = append(img.instructions, fmt.Sprintf("ADD %s %s", source, destination))
	return img
}

// Expose exposes ports
func (img *Image) Expose(ports []int) *Image {
	portStrs := make([]string, len(ports))
	for i, port := range ports {
		portStrs[i] = fmt.Sprintf("%d", port)
	}
	img.instructions = append(img.instructions, fmt.Sprintf("EXPOSE %s", strings.Join(portStrs, " ")))
	return img
}

// Label adds a label
func (img *Image) Label(key, value string) *Image {
	img.instructions = append(img.instructions, fmt.Sprintf("LABEL %s=\"%s\"", key, value))
	return img
}

// Volume adds volumes
func (img *Image) Volume(paths []string) *Image {
	pathsStr := strings.Join(paths, " ")
	img.instructions = append(img.instructions, fmt.Sprintf("VOLUME [%s]", pathsStr))
	return img
}

// AddLocalFile adds a local file to the image context
func (img *Image) AddLocalFile(localPath, remotePath string) *Image {
	img.contexts = append(img.contexts, ImageContext{
		SourcePath:  localPath,
		ArchivePath: localPath,
	})
	img.instructions = append(img.instructions, fmt.Sprintf("COPY %s %s", localPath, remotePath))
	return img
}

// AddLocalDir adds a local directory to the image context
func (img *Image) AddLocalDir(localPath, remotePath string) *Image {
	img.contexts = append(img.contexts, ImageContext{
		SourcePath:  localPath,
		ArchivePath: localPath,
	})
	img.instructions = append(img.instructions, fmt.Sprintf("COPY %s %s", localPath, remotePath))
	return img
}

// Dockerfile returns the Dockerfile content
func (img *Image) Dockerfile() string {
	return strings.Join(img.instructions, "\n")
}

// Contexts returns the build contexts
func (img *Image) Contexts() []ImageContext {
	return img.contexts
}
