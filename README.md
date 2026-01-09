# DOCFORGE 🔨

**Auto-generate production-grade documentation from any codebase in seconds.**

DOCFORGE is a CLI-first developer tool that scans real code repositories and automatically generates comprehensive, senior-engineer-quality documentation. Perfect for hackathons, onboarding, and keeping docs in sync with code.

## Features

- 🔍 **Smart Detection** - Automatically identifies project type (Node.js, Next.js, Laravel, PHP, Go, Python)
- 📦 **Dependency Analysis** - Parses package.json, composer.json, and more
- 🐳 **Docker Aware** - Detects and documents Docker configurations
- 🔐 **Environment Mapping** - Extracts and documents required env variables
- 📝 **Multiple Outputs** - Generates README, ARCHITECTURE, ENV, and ONBOARDING docs
- 🔥 **Rage Mode** - Adds senior-dev style warnings and red flags with `--rage` flag

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/yourusername/docforge.git
cd docforge

# Build the binary
go build -o forge main.go

# (Optional) Install globally
go install
```

### Quick Build

```bash
go build -o forge main.go
```

## Quick Start

```bash
# 1. Navigate to your project directory
cd /path/to/your/project

# 2. Initialize DOCFORGE
./forge init

# 3. Scan the repository
./forge scan

# 4. Generate documentation
./forge docs

# 5. (Optional) Generate with senior-dev warnings
./forge docs --rage
```

## Commands

### `forge init`

Initialize DOCFORGE configuration in the current directory.

```bash
forge init
forge init --name "My Project" --output "documentation"
```

**Flags:**
- `-n, --name` - Project name (defaults to directory name)
- `-o, --output` - Output directory for generated docs (default: "docs")

### `forge scan`

Analyze the repository structure and detect project type, dependencies, Docker config, and environment variables.

```bash
forge scan
forge scan --path ./src
```

**Flags:**
- `-p, --path` - Path to scan (default: current directory)

### `forge docs`

Generate production-grade documentation based on scan results.

```bash
forge docs
forge docs --rage
forge docs --output custom-docs
```

**Flags:**
- `--rage` - Enable aggressive senior-dev style output with warnings and red flags
- `-o, --output` - Override output directory from config

## Generated Documentation

DOCFORGE creates four markdown files:

### 📄 README.md
- Project overview
- Quick start guide
- Dependencies list
- Docker information
- Installation instructions

### 🏗️ ARCHITECTURE.md
- Project structure tree
- Technology stack
- Architecture patterns
- Data flow overview

### 🔐 ENV.md
- Required environment variables
- Variable descriptions
- Setup instructions
- Security reminders

### 👋 ONBOARDING.md
- Prerequisites
- Step-by-step setup
- Development workflow
- Common tasks
- Troubleshooting guide

## Rage Mode 🔥

Enable `--rage` mode for brutally honest documentation that includes:

- ⚠️ **Security warnings** - Missing env files, exposed secrets
- 🚨 **Red flags** - No tests, dependency hell, architectural issues
- 💀 **Reality checks** - Onboarding gotchas and survival tips
- 📝 **Strong language** - Professional but direct feedback

```bash
forge docs --rage
```

## Project Structure

```
docforge/
├── main.go              # Entry point
├── cmd/                 # CLI commands
│   ├── root.go          # Root command setup
│   ├── init.go          # Initialize configuration
│   ├── scan.go          # Repository scanning
│   └── docs.go          # Documentation generation
├── internal/
│   ├── scanner/         # Repository analysis
│   │   └── scanner.go   # Project detection, parsing
│   └── generator/       # Documentation generation
│       └── generator.go # Markdown file builders
└── go.mod               # Dependencies
```

## Supported Project Types

- ✅ **Next.js** - Detects next.config.* files
- ✅ **Node.js** - Detects package.json
- ✅ **Laravel** - Detects composer.json + artisan
- ✅ **PHP** - Detects composer.json
- ✅ **Go** - Detects go.mod
- ✅ **Python** - Detects requirements.txt or pyproject.toml

## Scanning Capabilities

### File Detection
- package.json / composer.json
- Dockerfile / docker-compose.yml
- .env.example / .env.sample
- Configuration files
- Project structure

### Dependency Parsing
- NPM packages (package.json)
- Composer packages (composer.json)
- Version extraction

### Docker Analysis
- Base images
- Exposed ports
- Service definitions
- Multi-container setups

### Environment Variables
- Variable names from .env.example
- Smart descriptions based on naming
- Security categorization

## Configuration

The `forge.config.json` file stores project settings:

```json
{
  "project_name": "my-project",
  "project_type": "nextjs",
  "output_dir": "docs",
  "scanned": true,
  "exclude_dirs": [
    "node_modules",
    "vendor",
    ".git",
    "dist",
    "build"
  ]
}
```

## Development

### Prerequisites
- Go 1.21 or higher

### Build
```bash
go build -o forge main.go
```

### Run Tests
```bash
go test ./...
```

### Add Dependencies
```bash
go get github.com/some/package
go mod tidy
```

## Demo Tips (Hackathon)

1. **Setup (10 seconds)** - Show `forge init` creating config
2. **Scan (20 seconds)** - Run `forge scan` on a real project
3. **Generate (15 seconds)** - Create docs with `forge docs`
4. **Rage Mode (30 seconds)** - Show `forge docs --rage` for entertainment
5. **Show Output (45 seconds)** - Open generated README and ARCHITECTURE files

Total: **< 2 minutes** ⏱️

## Roadmap

- [ ] AI integration for better text generation
- [ ] Support for more project types (Rust, Java, Ruby)
- [ ] Custom templates
- [ ] GitHub Action for automatic doc updates
- [ ] API documentation extraction
- [ ] Diagram generation

## Contributing

This is a hackathon project built for speed and practicality. Contributions welcome!

1. Fork the repo
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

MIT License - do whatever you want with this code.

## Why DOCFORGE?

Because documentation always lags behind code. DOCFORGE closes that gap by:

- ✅ Generating docs from ACTUAL code, not guesses
- ✅ Keeping docs synchronized with reality
- ✅ Saving hours of manual documentation work
- ✅ Helping new developers onboard faster
- ✅ Making your project look more professional

## Credits

Built with ☕ and 🔥 for developers who hate writing docs but love having them.

---

**DOCFORGE** - Documentation that doesn't lie, because it reads your code.
