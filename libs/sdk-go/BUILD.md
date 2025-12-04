# Build Guide for Daytona Go SDK

This SDK uses [Task](https://taskfile.dev/) for task automation and is integrated with NX for monorepo management.

## Prerequisites

### Install Task (recommended)

**macOS/Linux:**
```bash
brew install go-task/tap/go-task
```

## Using Task Directly

You can run tasks directly using the `task` command:

### Available Tasks

```bash
# Build the SDK
task build

# Run tests
task test

# Run tests with coverage
task test:coverage

# Run linters
task lint

# Format code
task fmt

# Clean build artifacts
task clean

# Run the examples
task run-examples

# Install development tools
task install-tools

# Run all CI checks
task ci

# See all available tasks
task --list
```

## Using NX

You can also run tasks through NX from the monorepo root:

```bash
# Build the Go SDK
nx build sdk-go

# Run tests
nx test sdk-go

# Run linters
nx lint sdk-go

# Run example
nx run-examples sdk-go

# Clean
nx clean sdk-go

# Run CI checks
nx ci sdk-go
```

## Development Workflow

### 1. Setup Development Environment

```bash
# Install Task
brew install go-task/tap/go-task

# Install development tools
task install-tools
```

### 2. Development

```bash
# Format code before committing
task fmt

# Run linters
task lint

# Run tests
task test
```

### 3. Before Committing

```bash
# Run all checks
task ci

# Or run everything
task all
```

## Common Tasks

### Running Tests

```bash
# Run all tests
task test

# Run tests with coverage report
task test:coverage

# Run quick tests (no race detector)
task test:short
```

### Code Quality

```bash
# Format code
task fmt

# Run linters
task lint
```

### Dependencies

```bash

# Tidy go.mod
task tidy
```

### Running Examples

```bash
# Set environment variables
export DAYTONA_API_KEY=your-api-key
export DAYTONA_API_URL=https://app.daytona.io/api

# Run the basic example
task run-examples
```

## CI/CD Integration

For CI/CD pipelines, use:

```bash
# Run all CI checks (lint, test, build)
task ci
```

This will:
1. Check code formatting
2. Run all tests with race detector
3. Build the SDK
4. Verify everything passes

## Additional Resources

- [Task Documentation](https://taskfile.dev/)
- [NX Documentation](https://nx.dev/)
- [Go Documentation](https://go.dev/doc/)
- [Daytona Documentation](https://www.daytona.io/docs)
