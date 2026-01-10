# DOCFORGE 🔨

**Auto-generate production-grade documentation from any codebase in seconds.**

DOCFORGE is a developer tool that scans real code repositories and automatically generates comprehensive, senior-engineer-quality documentation. Perfect for hackathons, onboarding, and keeping docs in sync with code.

## How DOCFORGE Works

DOCFORGE operates 100% locally on your machine:

1. **Automatic Setup** - DOCFORGE handles initialization and scanning automatically
2. **Code Analysis** - Scans your repository structure, dependencies, Docker config, and environment variables
3. **Documentation Generation** - Creates professional markdown files based on real code, not guesses
4. **No Cloud Required** - Everything runs locally, your code never leaves your machine

The engine is single-threaded and deterministic - same code always produces the same documentation.

## Ways to Use DOCFORGE

### CLI (Command Line)
```bash
# Generate documentation
forge docs

# Generate with Rage Mode
forge docs --rage
```

### Portable Runner (Windows)
1. Navigate to `dist/` folder
2. Double-click `run.bat`
3. Enter your project path
4. Select mode (Normal or Rage)
5. Done - check `<your-project>/docs/`

No installation, no PATH setup, no Go required.

### Web UI (Forge UI)
1. Start the web interface: `cd web && npm run dev`
2. Open http://localhost:3000
3. Enter project path
4. Toggle Rage Mode (optional)
5. Click "Generate Documentation"
6. View rendered docs in the browser

The Web UI triggers the same engine as the CLI - it's a control and visualization layer.

## Features

- 🔍 **Smart Detection** - Automatically identifies project type (Node.js, Next.js, Laravel, PHP, Go, Python)
- 📦 **Dependency Analysis** - Parses package.json, composer.json, and more
- 🐳 **Docker Aware** - Detects and documents Docker configurations
- 🔐 **Environment Mapping** - Extracts and documents required env variables
- 📝 **Multiple Outputs** - Generates README, ARCHITECTURE, ENV, and ONBOARDING docs
- 🔥 **Rage Mode** - Adds senior-dev style warnings and red flags (optional)
- 🏠 **100% Local** - No cloud, no uploads, no external dependencies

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
# Navigate to your project directory
cd /path/to/your/project

# Generate documentation (DOCFORGE handles setup automatically)
./forge docs

# Or with Rage Mode for senior-dev commentary
./forge docs --rage
```

That's it. DOCFORGE automatically handles initialization and scanning.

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

Rage Mode is an optional mode that adds brutally honest commentary:

- ⚠️ **Security warnings** - Missing env files, exposed secrets
- 🚨 **Red flags** - No tests, dependency issues, architectural problems
- 💀 **Reality checks** - Onboarding gotchas and survival tips
- 📝 **Strong language** - Professional but direct feedback

```bash
forge docs --rage
```

The OFF state is calm and professional. The ON state is aggressive and opinionated.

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
├── dist/                # Portable distribution
│   ├── run.bat          # Windows runner (no installation)
│   └── demo-project/    # Example project
├── web/                 # Web UI (Forge UI)
│   ├── app/             # Next.js pages
│   └── components/      # React components
└── go.mod               # Dependencies
```

## Supported Project Types

- ✅ **Next.js** - Detects next.config.* files
- ✅ **Node.js** - Detects package.json
- ✅ **Laravel** - Detects composer.json + artisan
- ✅ **PHP** - Detects composer.json
- ✅ **Go** - Detects go.mod
- ✅ **Python** - Detects requirements.txt or pyproject.toml

## Configuration

The `forge.config.json` file stores project settings and is created automatically:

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
- Node.js 18+ (for Web UI only)

### Build
```bash
go build -o forge main.go
```

### Build Web UI
```bash
cd web
npm install
npm run dev
```

### Run Tests
```bash
go test ./...
```

## Demo Tips (Hackathon)

**Using Portable Runner:**
1. **Setup (10 seconds)** - Double-click run.bat
2. **Select (10 seconds)** - Paste project path, choose mode
3. **Generate (30 seconds)** - DOCFORGE does everything automatically
4. **Show Output (60 seconds)** - Open generated files
5. **Rage Mode (30 seconds)** - Regenerate with rage for entertainment

**Using Web UI:**
1. **Launch (5 seconds)** - Show the interface
2. **Input (10 seconds)** - Paste project path, toggle Rage Mode
3. **Generate (30 seconds)** - Click button, show loading state
4. **View (60 seconds)** - Navigate tabs, show rendered markdown
5. **Explain (15 seconds)** - "Same engine, different interface"

Total: **< 2 minutes** ⏱️

## Roadmap

- [ ] AI integration for better text generation
- [ ] Support for more project types (Rust, Java, Ruby)
- [ ] Custom templates
- [ ] GitHub Action for automatic doc updates
- [ ] API documentation extraction
- [ ] Diagram generation
- [ ] macOS/Linux portable runners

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
- ✅ Running 100% locally (your code never leaves your machine)
- ✅ Handling setup automatically (no manual init/scan steps)
- ✅ Keeping docs synchronized with reality
- ✅ Saving hours of manual documentation work
- ✅ Helping new developers onboard faster
- ✅ Making your project look more professional

## Credits

Built with ☕ and 🔥 for developers who hate writing docs but love having them.

---

**DOCFORGE** - Documentation that doesn't lie, because it reads your code.
