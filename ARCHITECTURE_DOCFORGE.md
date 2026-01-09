# DOCFORGE - Technical Architecture

## Overview

DOCFORGE is a CLI tool written in Go that analyzes code repositories and generates production-grade documentation. It follows a simple pipeline architecture: **Scan → Analyze → Generate**.

## Design Principles

1. **No Hallucinations** - Only document what's actually detected in files
2. **Fast Execution** - Complete scan and generation in seconds
3. **Zero Configuration** - Works out of the box with sensible defaults
4. **Extensible** - Easy to add new project types and output formats
5. **Hackathon-Ready** - Prioritize working features over perfect code

## Architecture Diagram

```
┌─────────────┐
│   CLI User  │
└──────┬──────┘
       │
       ▼
┌─────────────────────────────────────────┐
│           Cobra CLI Layer               │
│  ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐  │
│  │ init │ │ scan │ │ docs │ │ root │  │
│  └──────┘ └──────┘ └──────┘ └──────┘  │
└─────────┬───────────────────┬───────────┘
          │                   │
          ▼                   ▼
    ┌──────────┐        ┌──────────┐
    │ Scanner  │        │Generator │
    │  Module  │        │  Module  │
    └──────────┘        └──────────┘
          │                   │
          ▼                   ▼
    ┌──────────┐        ┌──────────┐
    │   File   │        │ Markdown │
    │  System  │        │  Files   │
    └──────────┘        └──────────┘
```

## Component Breakdown

### 1. CLI Layer (`cmd/`)

Built with [Cobra](https://github.com/spf13/cobra), provides four main commands:

#### `root.go`
- Entry point for all commands
- Global flags (config file path)
- Version information
- Help system

#### `init.go`
- Creates `forge.config.json`
- Sets project name and output directory
- Initializes exclude patterns
- **Flow:** User input → Config creation → Disk write

#### `scan.go`
- Orchestrates repository scanning
- Loads config from disk
- Calls Scanner module
- Saves scan results to `.forge.scan.json`
- **Flow:** Load config → Scan files → Save results

#### `docs.go`
- Orchestrates documentation generation
- Loads config and scan results
- Calls Generator module
- Writes markdown files to output directory
- **Flow:** Load data → Generate docs → Write files

### 2. Scanner Module (`internal/scanner/`)

Responsible for analyzing the repository and extracting facts.

#### Key Functions

**`detectProjectType()`**
- Checks for marker files (package.json, composer.json, go.mod, etc.)
- Returns project type string
- Priority order: Next.js → Node.js → Laravel → PHP → Go → Python

**`scanStructure()`**
- Walks directory tree using `filepath.Walk`
- Counts files and directories
- Respects exclude patterns (node_modules, vendor, .git)
- Captures top-level folder structure

**`parsePackageJSON()` / `parseComposerJSON()`**
- Reads dependency files
- Parses JSON
- Extracts package names and versions
- Stores in map[string]string

**`checkDocker()`**
- Looks for Dockerfile and docker-compose.yml
- Parses Dockerfile for FROM and EXPOSE directives
- Parses docker-compose for service names
- Returns DockerInfo struct

**`parseEnvExample()`**
- Reads .env.example file
- Extracts variable names (left side of =)
- Ignores comments and empty lines
- Returns string slice

#### Data Structures

```go
type ScanResult struct {
    ProjectType  string            // "nodejs", "nextjs", "laravel", etc.
    TotalFiles   int               // Count of files scanned
    TotalDirs    int               // Count of directories
    Dependencies map[string]string // Package name → version
    HasDocker    bool              // Docker detected flag
    HasEnvFile   bool              // .env.example detected
    Structure    []string          // Top-level directories
    EnvVars      []string          // Environment variable names
    DockerInfo   *DockerInfo       // Docker details
}
```

### 3. Generator Module (`internal/generator/`)

Responsible for creating markdown documentation from scan results.

#### Key Functions

**`GenerateReadme()`**
- Project overview based on type
- Quick start instructions
- Dependencies list (first 10)
- Docker information
- Rage mode warnings

**`GenerateArchitecture()`**
- Project structure tree
- Technology stack
- Architecture patterns
- Data flow overview
- Rage mode red flags

**`GenerateEnv()`**
- Environment variables table
- Smart descriptions based on var names
- Setup instructions
- Security warnings

**`GenerateOnboarding()`**
- Prerequisites list
- Setup instructions
- Development workflow
- Common tasks
- Troubleshooting tips

#### Content Generation Strategy

1. **Template-based** - Use string builders with structured sections
2. **Context-aware** - Different content for different project types
3. **Fact-based** - Only include sections with actual data
4. **Rage mode** - Conditional warnings and red flags

#### Rage Mode Logic

Rage mode adds senior developer commentary:

- **Missing .env.example** → "RED FLAG" warning
- **No Docker** → "Works on my machine" warning
- **50+ dependencies** → "Dependency hell" warning
- **No test directory** → "No tests" red flag
- **Onboarding reality check** → Survival tips

### 4. Configuration System

#### `forge.config.json`
```json
{
  "project_name": "my-project",
  "project_type": "nextjs",
  "output_dir": "docs",
  "scanned": false,
  "exclude_dirs": ["node_modules", "vendor", ".git"]
}
```

#### `.forge.scan.json` (temporary)
Stores complete scan results for reuse between scan and docs commands.

## Data Flow

### Complete Workflow

```
1. forge init
   └─> Create forge.config.json

2. forge scan
   ├─> Read forge.config.json
   ├─> Detect project type
   ├─> Parse dependencies
   ├─> Check Docker
   ├─> Parse env vars
   ├─> Scan structure
   └─> Write .forge.scan.json

3. forge docs
   ├─> Read forge.config.json
   ├─> Read .forge.scan.json
   ├─> Generate README.md
   ├─> Generate ARCHITECTURE.md
   ├─> Generate ENV.md
   ├─> Generate ONBOARDING.md
   └─> Write to output_dir/
```

## File Detection Strategy

### Project Type Detection (Priority Order)

1. **Next.js**: next.config.js/mjs/ts exists
2. **Node.js**: package.json exists
3. **Laravel**: composer.json + artisan exists
4. **PHP**: composer.json exists
5. **Go**: go.mod exists
6. **Python**: requirements.txt or pyproject.toml exists

### Docker Detection

- **Dockerfile**: Parse for FROM (base image) and EXPOSE (ports)
- **docker-compose.yml**: Parse for service names under `services:`

### Environment Detection

- Check for: .env.example, .env.sample, .env.template
- Parse format: `KEY=value` (extract KEY)

## Error Handling

### Philosophy
- **Fail gracefully** - Missing files shouldn't crash the tool
- **Continue on errors** - Skip unparseable files, keep scanning
- **User-friendly messages** - Clear error messages with next steps

### Common Scenarios

| Scenario | Behavior |
|----------|----------|
| Config not found | Return error, suggest `forge init` |
| Scan not run | Return error, suggest `forge scan` |
| Project type unknown | Mark as "unknown", continue with generic docs |
| Parse error | Skip file, log warning, continue |
| No dependencies | Generate docs without dependency section |

## Performance Considerations

### Current Implementation
- **Synchronous scanning** - Single-threaded file walking
- **In-memory processing** - All scan results in memory
- **No caching** - Full rescan on each run

### Optimization Opportunities (Future)
- Parallel file parsing
- Incremental scanning (only changed files)
- Result caching with checksums
- Streaming large file parsing

## Testing Strategy

### Manual Testing
```bash
# Test on DOCFORGE itself
./forge init
./forge scan
./forge docs

# Test on different project types
cd /path/to/nextjs-project && forge scan
cd /path/to/laravel-project && forge scan
```

### Unit Testing (Future)
- Scanner detection logic
- Parser functions
- Generator output formatting
- Config validation

## Extension Points

### Adding New Project Types

1. Add detection in `detectProjectType()`:
```go
if s.fileExists("Cargo.toml") {
    return "rust", nil
}
```

2. Add dependency parser:
```go
func (s *Scanner) parseCargoToml(result *ScanResult) error {
    // Parse Cargo.toml dependencies
}
```

3. Add generator templates:
```go
func (g *Generator) getQuickStart() string {
    case "rust":
        return "cargo build && cargo run"
}
```

### Adding New Documentation Files

1. Create generator method:
```go
func (g *Generator) GenerateAPI(outputDir string) error {
    content := g.buildAPI()
    return g.writeFile(outputDir, "API.md", content)
}
```

2. Call from `cmd/docs.go`:
```go
if err := gen.GenerateAPI(outputDir); err != nil {
    return fmt.Errorf("failed to generate API: %w", err)
}
```

## Dependencies

### External Packages

- **cobra** (v1.8.0) - CLI framework
- **viper** (v1.18.2) - Configuration management (indirect via cobra)

### Standard Library Usage

- `os` - File operations
- `path/filepath` - Path manipulation
- `encoding/json` - Config and dependency parsing
- `strings` - Text processing
- `fmt` - String formatting

## Security Considerations

### File Access
- Respects exclude patterns to avoid sensitive directories
- No file modification (read-only operations)
- No network access

### Environment Variables
- Only reads .env.example (not .env)
- Extracts names only, not values
- Warns about sensitive variables in rage mode

### Dependencies
- Minimal external dependencies
- All dependencies from trusted sources
- No runtime code execution

## Future Enhancements

### Phase 2 (Post-Hackathon)
- [ ] AI integration for better text generation
- [ ] Custom template support
- [ ] API endpoint detection
- [ ] Database schema documentation

### Phase 3 (Production-Ready)
- [ ] GitHub Action integration
- [ ] CI/CD pipeline docs
- [ ] Diagram generation
- [ ] Multi-language support

### Phase 4 (Advanced)
- [ ] Web UI
- [ ] Plugin system
- [ ] Real-time updates
- [ ] Team collaboration features

## Known Limitations

1. **Simple parsing** - Uses regex/string matching, not AST parsing
2. **No code analysis** - Doesn't understand code logic
3. **English only** - Generated text is English
4. **Markdown only** - No HTML/PDF output
5. **No AI** - Text generation is template-based

## Conclusion

DOCFORGE prioritizes **speed and accuracy** over complexity. It's designed to be:
- Easy to understand
- Easy to extend
- Fast to execute
- Reliable in output

The architecture supports the hackathon goal: **demo-ready in under 2 minutes**.

---

*This document was written by a human, not generated by DOCFORGE (yet).*
