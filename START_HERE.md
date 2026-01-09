# 🔨 START HERE - DOCFORGE

**Welcome to DOCFORGE!** This is your starting point.

## 🎯 What is DOCFORGE?

DOCFORGE automatically generates production-grade documentation by scanning real code repositories. No AI hallucinations, just facts extracted from your actual files.

## ⚡ Quick Navigation

### 👤 I'm a USER
→ Read **[QUICKSTART.md](QUICKSTART.md)** (5 minutes to first docs)

### 🎤 I'm PRESENTING at a hackathon
→ Read **[DEMO.md](DEMO.md)** (< 2 minute demo script)

### 💻 I'm a DEVELOPER
→ Read **[ARCHITECTURE_DOCFORGE.md](ARCHITECTURE_DOCFORGE.md)** (technical deep dive)

### 🤝 I want to CONTRIBUTE
→ Read **[CONTRIBUTING.md](CONTRIBUTING.md)** (contribution guide)

### 📚 I want COMPLETE documentation
→ Read **[README.md](README.md)** (full feature guide)

## 🚀 Fastest Path to Running

### 1. Install Go
```bash
# Check if you have Go
go version

# Don't have it? Download from:
# https://go.dev/dl/
```

### 2. Build DOCFORGE
```bash
# Windows
.\build.bat

# Linux/macOS
./build.sh

# Or manually
go build -o forge main.go
```

### 3. Run on Any Project
```bash
# Navigate to your project
cd \path\to\your\project

# Three commands, that's it
forge init
forge scan
forge docs
```

### 4. Check Output
```bash
# Look in docs/ folder
# You'll find:
# - README.md
# - ARCHITECTURE.md
# - ENV.md
# - ONBOARDING.md
```

## 🔥 Try Rage Mode

```bash
forge docs --rage
```

This adds senior developer warnings, red flags, and brutally honest advice to your documentation. It's entertaining AND useful.

## 📖 Documentation Map

```
START_HERE.md           ← You are here
│
├── For Users
│   ├── QUICKSTART.md           # 5-minute getting started
│   ├── README.md               # Complete feature guide
│   └── SETUP.md                # Installation & build
│
├── For Presenters
│   ├── DEMO.md                 # Hackathon demo script
│   ├── CHECKLIST.md            # Pre-demo checklist
│   └── PROJECT_SUMMARY.md      # Project overview
│
├── For Developers
│   ├── ARCHITECTURE_DOCFORGE.md # Technical architecture
│   ├── CONTRIBUTING.md         # How to contribute
│   └── PROJECT_TREE.txt        # Project structure
│
└── Reference
    └── LICENSE                 # MIT License
```

## 🎨 What DOCFORGE Does

### Detects
- ✅ Project type (Next.js, Laravel, Node.js, PHP, Go, Python)
- ✅ Dependencies (package.json, composer.json)
- ✅ Docker setup (Dockerfile, docker-compose.yml)
- ✅ Environment variables (.env.example)
- ✅ Project structure

### Generates
- 📄 **README.md** - Overview, quick start, dependencies
- 🏗️ **ARCHITECTURE.md** - Structure, tech stack, patterns
- 🔐 **ENV.md** - Environment variables with descriptions
- 👋 **ONBOARDING.md** - Setup, workflow, troubleshooting

### Special Features
- 🔥 **Rage Mode** - Senior dev warnings and red flags
- ⚡ **Fast** - Completes in seconds
- 🎯 **Accurate** - Only documents what's actually there
- 🔧 **Extensible** - Easy to add new project types

## 🎯 Use Cases

### 1. Hackathon Projects
Generate professional docs in seconds to impress judges.

### 2. Onboarding New Developers
Give them comprehensive documentation automatically.

### 3. Open Source Projects
Keep docs in sync with code changes.

### 4. Client Projects
Deliver professional documentation with every project.

### 5. Personal Projects
Document your side projects without the pain.

## 🏗️ Project Structure

```
docforge/
├── main.go              # Entry point
├── cmd/                 # CLI commands
│   ├── root.go
│   ├── init.go
│   ├── scan.go
│   └── docs.go
├── internal/            # Core logic
│   ├── scanner/         # Repository analysis
│   └── generator/       # Doc generation
└── go.mod               # Dependencies
```

**Total:** ~1,400 lines of clean Go code

## 🎭 Demo in 2 Minutes

```bash
# 1. Init (10s)
forge init

# 2. Scan (20s)
forge scan

# 3. Generate (15s)
forge docs

# 4. Show output (30s)
cat docs/README.md

# 5. Rage mode (30s)
forge docs --rage

# 6. Show rage output (15s)
cat docs/ARCHITECTURE.md
```

**Total: 2:00** ⏱️

## 💡 Key Selling Points

### For Judges
- ✅ Solves real problem (outdated docs)
- ✅ Practical and usable today
- ✅ Fast and reliable
- ✅ Entertaining (rage mode)
- ✅ Extensible architecture

### For Users
- ✅ Saves hours of manual work
- ✅ Keeps docs synchronized
- ✅ Professional output
- ✅ Zero configuration
- ✅ Works on any project

### For Developers
- ✅ Clean Go code
- ✅ Well-documented
- ✅ Easy to extend
- ✅ No external APIs
- ✅ Cross-platform

## 🤔 FAQ

### Q: Does it use AI?
**A:** No. It's pure file parsing. This ensures accuracy and no hallucinations.

### Q: What if my project type isn't supported?
**A:** It still generates docs, just marks type as "unknown" and documents what it can detect.

### Q: Can I customize the output?
**A:** Yes, via config file. Custom templates are a planned feature.

### Q: Is it production-ready?
**A:** It's a hackathon MVP. Works great, but could use more features and testing.

### Q: Can I contribute?
**A:** Absolutely! See CONTRIBUTING.md.

## 🎓 Learning Resources

### Understanding the Code
1. Start with `main.go` (4 lines)
2. Read `cmd/root.go` (command setup)
3. Explore `internal/scanner/scanner.go` (detection logic)
4. Check `internal/generator/generator.go` (doc generation)

### Adding Features
- New project type? → Update `detectProjectType()`
- New doc file? → Add generator method
- New rage warnings? → Update rage mode functions

## 🚀 Next Steps

### Right Now
1. **Build it** - Run `build.bat` or `build.sh`
2. **Test it** - Run on a sample project
3. **Try rage mode** - See the entertaining output

### For Hackathon
1. **Read DEMO.md** - Learn the demo script
2. **Practice** - Time yourself (< 2 minutes)
3. **Prepare** - Check CHECKLIST.md

### For Development
1. **Read ARCHITECTURE_DOCFORGE.md** - Understand the design
2. **Check CONTRIBUTING.md** - Learn how to contribute
3. **Pick an issue** - Start coding

## 🏆 Success Stories (Potential)

- ✅ "Generated docs for my hackathon project in 30 seconds"
- ✅ "Onboarded 3 new devs with auto-generated guides"
- ✅ "Rage mode found issues I didn't know I had"
- ✅ "Saved 4 hours of manual documentation work"

## 📞 Get Help

- **Questions?** → Open a GitHub issue
- **Bugs?** → Open a GitHub issue
- **Ideas?** → Open a GitHub discussion
- **Urgent?** → Check existing documentation

## 🎉 You're Ready!

Pick your path:
- 🏃 **Quick start** → QUICKSTART.md
- 🎤 **Demo prep** → DEMO.md
- 💻 **Deep dive** → ARCHITECTURE_DOCFORGE.md
- 🤝 **Contribute** → CONTRIBUTING.md

---

**DOCFORGE - Documentation that doesn't lie, because it reads your code.**

Built with ☕ and 🔥 for developers who hate writing docs but love having them.

*Now go build something awesome!* 🚀
