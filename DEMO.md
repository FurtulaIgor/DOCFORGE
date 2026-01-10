# DOCFORGE - Hackathon Demo Script

**Time Target:** Under 2 minutes  
**Goal:** Show how DOCFORGE auto-generates production-grade documentation

## Three Demo Approaches

### Approach 1: Portable Runner (Easiest)

**Best for:** Non-technical judges, accessibility focus

**Setup (Before Demo):**
- Ensure `forge.exe` is in `dist/` folder
- Have a sample project path ready to paste

**Demo Script (90 seconds):**

#### 1. Introduction (10 seconds)
**SAY:** "DOCFORGE automatically generates documentation from real code. No installation required. Watch."

#### 2. Launch Runner (5 seconds)
Double-click `dist/run.bat`

**SAY:** "Just double-click. No Go, no PATH, no setup."

#### 3. Input Project (10 seconds)
Paste project path, press Enter

**SAY:** "Any project. Just paste the path."

#### 4. Select Mode (5 seconds)
Select option 1 or 2

**SAY:** "Normal or Rage Mode—we'll come back to that."

#### 5. Generate (30 seconds)
Watch automatic execution

**SAY:** "DOCFORGE handles everything automatically—initialization, scanning, generation. You never touch the CLI."

**POINT OUT:**
- "First-time setup detected. Initializing..."
- "Scanning project structure..."
- "Forging documentation..."

#### 6. Show Output (30 seconds)
Open generated files

**SAY:** "Four professional files in seconds. Real dependencies, real structure, real documentation."

---

### Approach 2: Web UI (Most Visual)

**Best for:** Technical judges, UX focus

**Setup (Before Demo):**
```bash
cd web
npm run dev
# Leave running at http://localhost:3000
```

**Demo Script (100 seconds):**

#### 1. Introduction (10 seconds)
**SAY:** "DOCFORGE generates documentation from real code. Here's the web interface."

#### 2. Show Interface (10 seconds)
Display landing page

**POINT OUT:**
- Project path input
- Rage Mode toggle (OFF by default)
- Clean, developer-focused design

#### 3. Input Project (10 seconds)
Enter project path

**SAY:** "Enter any local project path. DOCFORGE runs locally—your code never leaves your machine."

#### 4. Generate (35 seconds)
Click button, show loading state

**SAY:** "Same engine as the CLI, but visual. DOCFORGE handles init and scan automatically."

**SHOW:**
- Loading animation
- "Forging documentation..."

#### 5. View Docs (35 seconds)
Navigate through tabs

**SAY:** "Clean rendering. Tabs for each doc. Copy or download anytime."

**POINT OUT:**
- README, Architecture, Environment, Onboarding tabs
- Copy and Download buttons
- Professional markdown rendering

---

### Approach 3: CLI (Fastest)

**Best for:** Developer judges, speed focus

**Setup (Before Demo):**
```bash
# Have forge.exe built and ready
cd /path/to/sample-project
```

**Demo Script (80 seconds):**

#### 1. Introduction (10 seconds)
**SAY:** "DOCFORGE generates documentation from real code. Command-line first. Watch the speed."

#### 2. Generate (10 seconds)
```bash
forge docs
```

**SAY:** "One command. DOCFORGE handles setup automatically."

#### 3. Wait (15 seconds)
Show automatic execution

**POINT OUT:**
- Automatic initialization (if first time)
- Automatic scanning
- Documentation generation

#### 4. Show Output (20 seconds)
```bash
cat docs/README.md | head -20
```

**SAY:** "Real dependencies. Real structure. Generated in seconds."

#### 5. Rage Mode (25 seconds)
```bash
forge docs --rage
cat docs/ARCHITECTURE.md | grep "🚨"
```

**SAY:** "Rage Mode adds senior dev commentary. Warnings, red flags, survival tips."

**SHOW:**
- "🚨 NO TEST DIRECTORY - Set up testing NOW!"
- "⚠️ NO ENV EXAMPLE FILE - This is a RED FLAG"

---

## Rage Mode Explanation (Use in Any Approach)

**SAY:** 

"Rage Mode is optional. OFF by default—calm and professional. Enable it for senior developer commentary with warnings and red flags. It makes documentation entertaining AND useful."

**SHOW EXAMPLES:**

Regular:
> "This is a Next.js application with dependencies."

Rage:
> "⚠️ NO ENV EXAMPLE FILE - New developers will have ZERO idea what they need. Fix this immediately."

---

## Key Points to Emphasize (Any Approach)

✅ **Local Execution** - "Your code never leaves your machine"  
✅ **Zero-Thought Flow** - "DOCFORGE handles setup automatically"  
✅ **Multiple Interfaces** - "CLI, portable runner, or web UI—same engine"  
✅ **Real Analysis** - "Based on actual code, not AI guesses"  
✅ **Speed** - "Documentation in seconds, not hours"

---

## Demo Timing Comparison

| Approach | Total Time | Best For |
|----------|-----------|----------|
| Portable Runner | ~90s | Non-technical judges, ease of use |
| Web UI | ~100s | Visual demos, UX focus |
| CLI | ~80s | Developer audience, speed |

---

## Backup Talking Points

- "Works with Node.js, Next.js, Laravel, PHP, Go, Python projects"
- "Perfect for onboarding new developers"
- "Keeps docs in sync with code"
- "Built for hackathons—instant professional docs"
- "Three interfaces, one documentation engine"

---

## Common Questions

**Q: Does it use AI?**  
A: Not in v1.0. Pure file parsing and pattern detection. No hallucinations.

**Q: Does it upload my code?**  
A: No. 100% local execution. Your code never leaves your machine.

**Q: Do I need to run init or scan?**  
A: No. DOCFORGE handles that automatically. You just generate.

**Q: Why three interfaces?**  
A: Flexibility. Developers love CLI. Non-developers prefer portable runner. Demos look great with Web UI.

---

## Pro Tips

1. **Choose your audience** - Technical → CLI or Web UI, Non-technical → Portable runner
2. **Pre-build** - Have binaries ready
3. **Clean slate** - Delete old configs and docs folders
4. **Interesting project** - Use one with Docker, env vars, dependencies
5. **Rage mode last** - It's the crowd pleaser

---

**Remember:** The goal is to show documentation can be FAST, ACCURATE, LOCAL, and HELPFUL. DOCFORGE makes that possible.
