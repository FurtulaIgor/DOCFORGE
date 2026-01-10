# DOCFORGE - Quick Start Guide

Get up and running in 5 minutes.

## Three Ways to Use DOCFORGE

### Option 1: Portable Runner (Easiest - No Installation)

**Windows only (v1.0)**

1. Navigate to `dist/` folder in this repository
2. Double-click `run.bat`
3. When prompted:
   - Enter the full path to your project
   - Choose Normal or Rage mode
4. Done! Check `<your-project>/docs/` for generated files

**No Go required. No PATH setup. No manual commands.**

DOCFORGE handles initialization and scanning automatically.

---

### Option 2: CLI (For Developers)

#### Step 1: Install Go

**Don't have Go?** Download from [https://go.dev/dl/](https://go.dev/dl/)

Verify installation:
```bash
go version
# Should show: go version go1.21.x or higher
```

#### Step 2: Build DOCFORGE

```bash
# Navigate to DOCFORGE repository
cd d:\PROJEKTI\DOCFORGE

# Build
go build -o forge main.go        # Linux/macOS
go build -o forge.exe main.go    # Windows
```

#### Step 3: Use It

```bash
# Navigate to any project
cd \path\to\your\project

# Generate documentation (DOCFORGE handles setup automatically)
forge docs

# Or with Rage Mode
forge docs --rage
```

That's it. DOCFORGE automatically handles initialization and scanning.

---

### Option 3: Web UI (Visual Interface)

#### Step 1: Install Node.js

Download from [https://nodejs.org/](https://nodejs.org/)

#### Step 2: Start the Web UI

```bash
cd d:\PROJEKTI\DOCFORGE\web
npm install
npm run dev
```

#### Step 3: Use the Interface

1. Open http://localhost:3000 in your browser
2. Enter your project path
3. Toggle Rage Mode (optional)
4. Click "Generate Documentation"
5. View rendered docs in the browser

The Web UI triggers the same engine as the CLI.

---

## What Gets Generated?

```
<your-project>/
└── docs/
    ├── README.md        ← Project overview
    ├── ARCHITECTURE.md  ← System design
    ├── ENV.md           ← Environment variables
    └── ONBOARDING.md    ← Setup guide
```

## What Gets Detected?

✅ Project type (Next.js, Laravel, Node.js, PHP, Go, Python)  
✅ Dependencies from package.json or composer.json  
✅ Docker configuration (Dockerfile, docker-compose.yml)  
✅ Environment variables from .env.example  
✅ Project structure and folder layout

## Rage Mode 🔥

Rage Mode adds senior developer commentary:

**OFF (default):** Professional, calm documentation  
**ON:** Aggressive warnings, red flags, survival tips

Enable via:
- **CLI:** `forge docs --rage`
- **Portable:** Select option 2 when prompted
- **Web UI:** Toggle the Rage Mode switch

## Common Questions

### "Do I need to run init or scan manually?"
No. DOCFORGE handles setup automatically. Just generate.

### "Does it work without Go?"
Yes, if you use the portable runner (`dist/run.bat`).

### "Does it upload my code?"
No. DOCFORGE runs 100% locally. Your code never leaves your machine.

### "Can I use the Web UI for any project?"
Yes. Enter any local project path and it works the same as the CLI.

## Troubleshooting

### Portable Runner

**"forge.exe not found"**  
→ Make sure `forge.exe` is in the same folder as `run.bat`

**"Path not found"**  
→ Use absolute paths like `C:\Projects\MyApp`, not relative paths

### CLI

**"go: command not found"**  
→ Install Go from https://go.dev/dl/

**"forge: command not found"**  
→ Use `./forge` (Linux/macOS) or `.\forge.exe` (Windows)

### Web UI

**"DOCFORGE executable not found"**  
→ Build `forge.exe` in the repository root first

## Example Workflows

### Using Portable Runner
```
1. Open dist/run.bat
2. Paste: C:\Users\Me\Projects\MyApp
3. Select: 1 (Normal) or 2 (Rage)
4. Done! Check C:\Users\Me\Projects\MyApp\docs\
```

### Using CLI
```bash
# Build once
cd d:\PROJEKTI\DOCFORGE
go build -o forge.exe main.go

# Use anywhere
cd \path\to\nextjs-app
d:\PROJEKTI\DOCFORGE\forge.exe docs
```

### Using Web UI
```
1. cd d:\PROJEKTI\DOCFORGE\web
2. npm run dev
3. Open http://localhost:3000
4. Enter project path
5. Click Generate
```

## Pro Tips

💡 Use portable runner for non-technical users  
💡 Use CLI for fastest workflow  
💡 Use Web UI for visual feedback and demos  
💡 Enable Rage Mode for entertaining documentation  
💡 Re-run docs generation anytime code changes

---

## Next Steps

- Read **README.md** for complete documentation
- Check **DEMO.md** for hackathon demo script
- See **dist/README_FIRST.md** for portable runner details

---

**That's it! You're ready to generate documentation.**

Questions? Check the full README.md or open an issue.
