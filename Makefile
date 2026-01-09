# DOCFORGE Makefile

.PHONY: build clean install run test demo help

# Binary name
BINARY_NAME=forge
BUILD_DIR=.

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build the binary
build:
	@echo "Building DOCFORGE..."
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) -v main.go
	@echo "✅ Build complete: ./$(BINARY_NAME)"

# Build for multiple platforms
build-all: build-linux build-windows build-mac

build-linux:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-linux -v main.go

build-windows:
	@echo "Building for Windows..."
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-windows.exe -v main.go

build-mac:
	@echo "Building for macOS..."
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME)-mac -v main.go

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f $(BUILD_DIR)/$(BINARY_NAME)
	rm -f $(BUILD_DIR)/$(BINARY_NAME)-*
	rm -f forge.config.json
	rm -f .forge.scan.json
	@echo "✅ Clean complete"

# Install to $GOPATH/bin
install:
	@echo "Installing DOCFORGE..."
	$(GOCMD) install
	@echo "✅ Installed to $$GOPATH/bin/$(BINARY_NAME)"

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOGET) -v ./...
	$(GOMOD) tidy
	@echo "✅ Dependencies updated"

# Run the tool on current directory (demo)
demo: build
	@echo "Running DOCFORGE demo..."
	./$(BINARY_NAME) init --name "DOCFORGE"
	./$(BINARY_NAME) scan
	./$(BINARY_NAME) docs --rage
	@echo "✅ Demo complete! Check ./docs/"

# Quick run without building
run:
	$(GOCMD) run main.go

# Display help
help:
	@echo "DOCFORGE Makefile Commands:"
	@echo ""
	@echo "  make build        - Build the binary"
	@echo "  make build-all    - Build for Linux, Windows, and macOS"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make install      - Install to \$$GOPATH/bin"
	@echo "  make test         - Run tests"
	@echo "  make deps         - Download and tidy dependencies"
	@echo "  make demo         - Run a full demo"
	@echo "  make run          - Run without building"
	@echo "  make help         - Show this help message"
	@echo ""

# Default target
.DEFAULT_GOAL := build
