# DOCFORGE - Quick Start Guide

Get up and running in 5 minutes.

## Step 1: Install Go

**Don't have Go?** Download from [https://go.dev/dl/](https://go.dev/dl/)

Verify installation:
```bash
go version
# Should show: go version go1.21.x or higher
```

## Step 2: Get DOCFORGE

```bash
# Clone or download the repository
cd d:\PROJEKTI\DOCFORGE
```

## Step 3: Build

### Windows
```powershell
.\build.bat
```

### Linux/macOS
```bash
chmod +x build.sh
./build.sh
```

### Manual Build
```bash
go mod download
go build -o forge main.go        # Linux/macOS
go build -o forge.exe main.go    # Windows
```

## Step 4: First Run

```bash
# Navigate to any project
cd \path\to\your\project

# Initialize DOCFORGE
forge init

# Scan the project
forge scan

# Generate documentation
forge docs
```

## Step 5: Check Output

```bash
# Look in the docs/ folder
ls docs/

# You should see:
# - README.md
# - ARCHITECTURE.md
# - ENV.md
# - ONBOARDING.md
```

## 🔥 Try Rage Mode

```bash
forge docs --rage
```

This adds senior developer warnings and red flags to the documentation.

## Common Commands

```bash
# Initialize with custom name
forge init --name "My Awesome Project"

# Scan specific directory
forge scan --path ./src

# Generate to custom directory
forge docs --output documentation

# Show help
forge --help
forge init --help
forge scan --help
forge docs --help
```

## What Gets Detected?

✅ Project type (Next.js, Laravel, Node.js, PHP, Go, Python)
✅ Dependencies from package.json or composer.json
✅ Docker configuration (Dockerfile, docker-compose.yml)
✅ Environment variables from .env.example
✅ Project structure and folder layout

## Troubleshooting

### "go: command not found"
Install Go from https://go.dev/dl/

### "forge: command not found"
Use `./forge` (Linux/macOS) or `.\forge.exe` (Windows)

### "config not found"
Run `forge init` first

### "not scanned yet"
Run `forge scan` before `forge docs`

## Next Steps

- Read **README.md** for full documentation
- Check **DEMO.md** for hackathon demo script
- See **ARCHITECTURE_DOCFORGE.md** for technical details
- Review **CONTRIBUTING.md** to contribute

## Example Workflow

```bash
# 1. Build DOCFORGE
cd d:\PROJEKTI\DOCFORGE
go build -o forge.exe main.go

# 2. Test on a project
cd \path\to\nextjs-app
d:\PROJEKTI\DOCFORGE\forge.exe init
d:\PROJEKTI\DOCFORGE\forge.exe scan
d:\PROJEKTI\DOCFORGE\forge.exe docs

# 3. Check the generated docs
start docs\README.md
```

## Pro Tips

💡 Run `forge scan` whenever your dependencies change
💡 Use `--rage` mode for entertaining documentation
💡 Commit generated docs to git for team visibility
💡 Re-run `forge docs` to update documentation

---

**That's it! You're ready to generate documentation.**

Questions? Check the full README.md or open an issue.
