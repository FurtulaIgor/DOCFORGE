#!/bin/bash

# DOCFORGE Build Script for Linux/macOS

set -e

echo "========================================"
echo "Building DOCFORGE..."
echo "========================================"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "[ERROR] Go is not installed or not in PATH"
    echo ""
    echo "Please install Go from: https://go.dev/dl/"
    echo ""
    exit 1
fi

echo "[1/3] Checking Go version..."
go version
echo ""

echo "[2/3] Downloading dependencies..."
go mod download
echo ""

echo "[3/3] Building binary..."
go build -o forge main.go
echo ""

echo "========================================"
echo "Build successful!"
echo "========================================"
echo ""
echo "Binary created: ./forge"
echo ""
echo "Quick start:"
echo "  ./forge init"
echo "  ./forge scan"
echo "  ./forge docs"
echo ""
echo "For rage mode:"
echo "  ./forge docs --rage"
echo ""

# Make executable
chmod +x forge

echo "Binary is executable and ready to use!"
