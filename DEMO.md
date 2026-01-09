# DOCFORGE - Hackathon Demo Script

**Time Target:** Under 2 minutes
**Goal:** Show how DOCFORGE auto-generates production-grade documentation

## Setup (Before Demo)

```bash
# Build the binary
make build

# Have a sample project ready (or use DOCFORGE itself)
cd /path/to/sample-project
```

## Demo Script

### 1. Introduction (10 seconds)

**SAY:** "DOCFORGE automatically generates documentation by scanning real code repositories. Watch this."

### 2. Initialize (10 seconds)

```bash
./forge init
```

**SAY:** "First, we initialize the config. It detects the project name and sets up defaults."

**SHOW:** The `forge.config.json` file created

### 3. Scan Repository (20 seconds)

```bash
./forge scan
```

**SAY:** "Now we scan the repository. DOCFORGE detects the project type, dependencies, Docker config, and environment variables."

**POINT OUT:**
- ✅ Project type detected (Next.js, Laravel, etc.)
- ✅ Dependencies found
- ✅ Docker configuration detected
- ✅ Environment variables parsed

### 4. Generate Documentation (15 seconds)

```bash
./forge docs
```

**SAY:** "And now we generate the documentation. Four files in seconds."

**SHOW:** Files created in `docs/` directory:
- README.md
- ARCHITECTURE.md
- ENV.md
- ONBOARDING.md

### 5. Show Generated Content (30 seconds)

**Open `docs/README.md`**

**SAY:** "This isn't template junk. It's based on actual code analysis."

**POINT OUT:**
- Real dependencies listed
- Actual project structure
- Docker commands (if detected)
- Environment variables documented

### 6. RAGE MODE 🔥 (30 seconds)

```bash
./forge docs --rage
```

**SAY:** "Now for the fun part - RAGE MODE. This is documentation from a senior engineer who's seen it all."

**Open updated docs and SHOW:**
- ⚠️ Warnings about missing env files
- 🚨 Red flags about no tests
- 💀 Reality checks in onboarding
- 🔥 Brutally honest advice

**SAY:** "This is documentation that actually helps developers, not just checks boxes."

### 7. Wrap Up (10 seconds)

**SAY:** 
"That's DOCFORGE. Real documentation from real code, in under a minute. No hallucinations, no guessing, just facts extracted from your repository."

---

## Key Points to Emphasize

✅ **Speed** - Documentation in seconds, not hours
✅ **Accuracy** - Based on actual file detection, not AI guesswork
✅ **Completeness** - README, Architecture, Environment, and Onboarding
✅ **Personality** - Rage mode makes docs entertaining and useful
✅ **Real-World** - Built for actual developer workflows

## Backup Talking Points

- "Works with Node.js, Next.js, Laravel, PHP, Go, Python projects"
- "Perfect for onboarding new developers"
- "Keeps docs in sync with code"
- "Great for hackathons - instant professional docs"
- "Built in Go, runs anywhere"

## Common Questions

**Q: Does it use AI?**
A: Not in the MVP. It's pure file parsing and pattern detection. AI could enhance text generation later.

**Q: What if my project type isn't supported?**
A: It still generates docs, just marks the type as 'unknown' and focuses on what it can detect.

**Q: Can I customize the output?**
A: Config file controls output directory. Template customization could be a future feature.

**Q: Why not just use AI to write docs?**
A: AI hallucinates. DOCFORGE only documents what it actually finds in your code.

## Demo Timing Breakdown

| Step | Time | Cumulative |
|------|------|------------|
| Intro | 10s | 10s |
| Init | 10s | 20s |
| Scan | 20s | 40s |
| Generate | 15s | 55s |
| Show Output | 30s | 1:25 |
| Rage Mode | 30s | 1:55 |
| Wrap Up | 10s | 2:05 |

**Total: ~2 minutes**

## Pro Tips

1. **Pre-build** - Have the binary ready
2. **Clean slate** - Delete old forge.config.json and docs/ folder
3. **Fast terminal** - Use a terminal with good readability
4. **Interesting project** - Demo on a project with Docker, env vars, etc.
5. **Rage mode last** - It's the crowd pleaser

---

**Remember:** The goal is to show that documentation can be FAST, ACCURATE, and actually HELPFUL. DOCFORGE makes that possible.
