# Contributing to DOCFORGE

Thanks for your interest in contributing to DOCFORGE! This is a hackathon project that prioritizes speed and practicality.

## Development Setup

### Prerequisites
- Go 1.21 or higher
- Git

### Getting Started

```bash
# Clone the repository
git clone https://github.com/yourusername/docforge.git
cd docforge

# Install dependencies
go mod download

# Build the project
make build

# Run tests
make test
```

## Project Structure

```
docforge/
├── main.go              # Entry point
├── cmd/                 # CLI commands (cobra)
│   ├── root.go          # Root command
│   ├── init.go          # Initialize config
│   ├── scan.go          # Scan repository
│   └── docs.go          # Generate docs
├── internal/
│   ├── scanner/         # Repository scanning logic
│   │   └── scanner.go
│   └── generator/       # Documentation generation
│       └── generator.go
└── go.mod
```

## How to Contribute

### Adding a New Project Type

1. Update `detectProjectType()` in `internal/scanner/scanner.go`
2. Add parsing logic for dependencies (if needed)
3. Update documentation templates in `internal/generator/generator.go`

Example:
```go
// In scanner.go
if s.fileExists("Cargo.toml") {
    return "rust", nil
}
```

### Adding a New Documentation File

1. Add a new method in `internal/generator/generator.go`
2. Call it from `cmd/docs.go`
3. Update README to document the new output

### Improving Detection Logic

The scanner uses simple file detection. Improvements welcome:
- Better dependency parsing
- More accurate project type detection
- Enhanced Docker analysis
- API endpoint detection

## Code Style

- Use `gofmt` for formatting
- Add comments for exported functions
- Keep functions focused and small
- Prefer clarity over cleverness

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Test on a real project
./forge init
./forge scan
./forge docs
```

## Pull Request Process

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Test thoroughly
5. Commit with clear messages
6. Push to your fork
7. Open a Pull Request

### PR Guidelines

- **Title:** Clear and descriptive
- **Description:** What does it do and why?
- **Testing:** How did you test it?
- **Breaking Changes:** Call them out clearly

## Ideas for Contribution

### High Priority
- [ ] Add more project type support (Rust, Java, Ruby)
- [ ] Improve dependency parsing accuracy
- [ ] Add API endpoint detection
- [ ] Better error handling and messages

### Medium Priority
- [ ] Custom template support
- [ ] Configuration file validation
- [ ] Incremental scanning (only changed files)
- [ ] Output format options (HTML, PDF)

### Low Priority / Nice to Have
- [ ] AI integration for better text generation
- [ ] Diagram generation (architecture diagrams)
- [ ] GitHub Action for auto-doc updates
- [ ] Web UI for configuration
- [ ] Plugin system for custom scanners

## Rage Mode Contributions

Adding new rage mode warnings? Keep it:
- **Professional** - No vulgar language
- **Helpful** - Point out real issues
- **Entertaining** - Senior dev humor is welcome
- **Actionable** - Tell them what to fix

## Questions?

Open an issue or start a discussion. This is a learning-friendly project!

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

**Remember:** This is a hackathon project. Perfect is the enemy of done. Ship it! 🚀
