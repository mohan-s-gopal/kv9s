#!/bin/bash

# Setup script for kv9s development

set -e

echo "Setting up kv9s development environment..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Go is not installed. Please install Go 1.21 or later."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | cut -d' ' -f3 | cut -d'.' -f1,2)
REQUIRED_VERSION="1.21"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "Go version $GO_VERSION is too old. Please install Go $REQUIRED_VERSION or later."
    exit 1
fi

echo "Go version: $GO_VERSION ✓"

# Install dependencies
echo "Installing dependencies..."
go mod download

# Build the application
echo "Building kv9s..."
make build

# Run tests
echo "Running tests..."
go test ./...

# Create example config
echo "Creating example config..."
mkdir -p ~/.kv9s
if [ ! -f ~/.kv9s/config.json ]; then
    cp config.example.json ~/.kv9s/config.json
    echo "Example config created at ~/.kv9s/config.json"
fi

echo ""
echo "Setup complete! 🎉"
echo ""
echo "To get started:"
echo "  ./kv9s -help    # Show help"
echo "  ./kv9s          # Connect to localhost:6379"
echo "  make run                    # Run with make"
echo ""
echo "For more information, see README.md and docs/USAGE.md"
