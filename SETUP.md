# DOCFORGE Setup Guide

## Prerequisites

### Install Go

DOCFORGE requires Go 1.21 or higher.

#### Windows

1. Download Go from [https://go.dev/dl/](https://go.dev/dl/)
2. Run the installer (e.g., `go1.21.windows-amd64.msi`)
3. Verify installation:
   ```powershell
   go version
   ```

#### macOS

```bash
# Using Homebrew
brew install go

# Verify
go version
```

#### Linux

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install golang-go

# Fedora
sudo dnf install golang

# Verify
go version
```

## Building DOCFORGE

### Option 1: Using Make (Linux/macOS)

```bash
# Build the binary
make build

# This creates ./forge executable
```

### Option 2: Using Go directly (All platforms)

```bash
# Download dependencies
go mod download

# Build for your platform
go build -o forge main.go        # Linux/macOS
go build -o forge.exe main.go    # Windows
```

### Option 3: Using build script (Windows)

```powershell
# Run the build script
.\build.bat
```

## Verify Installation

```bash
# Check the binary was created
./forge --version    # Linux/macOS
.\forge.exe --version  # Windows

# Should output: forge version 0.1.0
```

## Quick Test

```bash
# Initialize in current directory
./forge init

# Scan the DOCFORGE project itself
./forge scan

# Generate documentation
./forge docs

# Check the output
ls docs/  # Should see README.md, ARCHITECTURE.md, etc.
```

## Installing Globally

### Linux/macOS

```bash
# Option 1: Using make
sudo make install

# Option 2: Manual
sudo cp forge /usr/local/bin/
forge --version
```

### Windows

1. Copy `forge.exe` to a directory in your PATH
2. Or add the DOCFORGE directory to your PATH:
   - Open System Properties → Environment Variables
   - Edit PATH variable
   - Add `D:\PROJEKTI\DOCFORGE`
   - Restart terminal

## Troubleshooting

### "go: command not found"

Go is not installed or not in PATH. Follow the installation steps above.

### "cannot find package"

Run `go mod download` to fetch dependencies.

### "permission denied" (Linux/macOS)

Make the binary executable:
```bash
chmod +x forge
```

### Build fails with module errors

```bash
# Clean and rebuild
go clean -modcache
go mod download
go build -o forge main.go
```

## Development Setup

If you want to contribute or modify DOCFORGE:

```bash
# Clone the repository
git clone <your-fork-url>
cd docforge

# Install dependencies
go mod download

# Run without building
go run main.go init

# Run tests
go test ./...

# Build with debug info
go build -v -o forge main.go
```

## Next Steps

Once built, check out:
- `README.md` - Full feature documentation
- `DEMO.md` - Hackathon demo script
- `CONTRIBUTING.md` - How to contribute

## Quick Reference

```bash
# Build
go build -o forge main.go

# Run
./forge init
./forge scan
./forge docs
./forge docs --rage

# Clean
rm forge forge.exe forge.config.json .forge.scan.json
rm -rf docs/
```

---

**Need help?** Open an issue on GitHub or check the documentation.
