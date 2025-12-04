// Copyright 2025 Daytona Platforms Inc.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"github.com/daytonaio/daytona/libs/sdk-go/pkg/daytona"
)

func main() {
	ctx := context.Background()

	// Object Storage Configuration
	// These values should match your S3-compatible storage setup
	// For AWS S3, use format: https://s3.<region>.amazonaws.com
	// For MinIO or other S3-compatible storage, use your endpoint URL
	config := daytona.ObjectStorageConfig{
		EndpointURL:     os.Getenv("S3_ENDPOINT_URL"),      // e.g., "https://s3.us-east-1.amazonaws.com"
		AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),     // Your access key
		SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"), // Your secret key
		SessionToken:    nil,                               // Optional session token for temporary credentials
		BucketName:      "daytona-volume-builds",           // Bucket name (defaults to "daytona-volume-builds" if empty)
	}

	// Validate required environment variables
	if config.EndpointURL == "" || config.AccessKeyID == "" || config.SecretAccessKey == "" {
		log.Fatalf("Please set S3_ENDPOINT_URL, S3_ACCESS_KEY_ID, and S3_SECRET_ACCESS_KEY environment variables")
	}

	// Create object storage client
	objStorage := daytona.NewObjectStorage(config)
	log.Println("✓ Object storage client created")

	// Example 1: Create a temporary directory with test files
	log.Println("\nPreparing test files...")
	tempDir, err := os.MkdirTemp("", "daytona-test-*")
	if err != nil {
		log.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)
	log.Printf("✓ Created temp directory: %s\n", tempDir)

	// Create test files
	testFiles := map[string]string{
		"README.md":    "# Test Project\nThis is a test file for object storage.",
		"config.json":  `{"version": "1.0", "name": "test"}`,
		"src/main.go":  "package main\n\nfunc main() {\n\tprintln(\"Hello, World!\")\n}",
		"src/utils.go": "package main\n\nfunc helper() string {\n\treturn \"helper\"\n}",
	}

	for filePath, content := range testFiles {
		fullPath := filepath.Join(tempDir, filePath)
		dir := filepath.Dir(fullPath)

		// Create directory if needed
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create directory %s: %v", dir, err)
		}

		// Write file
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			log.Fatalf("Failed to write file %s: %v", fullPath, err)
		}
		log.Printf("✓ Created test file: %s\n", filePath)
	}

	// Example 2: Upload directory to object storage
	log.Println("\nUploading directory to object storage...")
	organizationID := "test-org"
	archiveBasePath := "test-project" // This will be the base path in the tar archive

	pathHash, err := objStorage.Upload(ctx, tempDir, organizationID, archiveBasePath)
	if err != nil {
		log.Fatalf("Failed to upload to object storage: %v", err)
	}
	log.Printf("✓ Uploaded to object storage with hash: %s\n", pathHash)
	log.Printf("  S3 key: %s/%s/context.tar\n", organizationID, pathHash)

	// Example 3: Upload the same directory again (should detect it already exists)
	log.Println("\nAttempting to upload the same directory again...")
	pathHash2, err := objStorage.Upload(ctx, tempDir, organizationID, archiveBasePath)
	if err != nil {
		log.Fatalf("Failed to upload to object storage: %v", err)
	}

	if pathHash == pathHash2 {
		log.Printf("✓ Detected existing upload (same hash: %s)\n", pathHash2)
		log.Println("  Upload was skipped - file already exists in S3")
	} else {
		log.Printf("⚠ Different hash returned: %s\n", pathHash2)
	}

	// Example 4: Upload a single file
	log.Println("\nUploading a single file...")
	singleFile := filepath.Join(tempDir, "README.md")
	singleFileHash, err := objStorage.Upload(ctx, singleFile, organizationID, "readme.md")
	if err != nil {
		log.Fatalf("Failed to upload single file: %v", err)
	}
	log.Printf("✓ Uploaded single file with hash: %s\n", singleFileHash)
	log.Printf("  S3 key: %s/%s/context.tar\n", organizationID, singleFileHash)
}
