# DOCFORGE - Zero-Install Documentation Generator

**Generate comprehensive documentation from your codebase in 3 steps.**

No installation. No configuration. No Go knowledge required.

---

## Quick Start (3 Steps)

### 1. Open This Folder
You're already here! This folder contains everything you need.

### 2. Run `run.bat`
Double-click `run.bat` to start DOCFORGE.

### 3. Follow the Prompts
- **Enter your project path** (you can drag and drop the folder)
- **Choose a mode**:
  - **Normal Mode**: Standard documentation (recommended for most projects)
  - **Rage Mode 🔥**: Exhaustive analysis with maximum detail

That's it. Your documentation will be generated in `<your-project>/docs/`.

---

## What You Get

DOCFORGE analyzes your real codebase and generates:

- **README.md** - Project overview, features, and setup instructions
- **ARCHITECTURE.md** - System design, patterns, and component relationships
- **ENV.md** - Environment variables and configuration (if detected)
- **ONBOARDING.md** - New developer guide and contribution workflow

All files are written in clean, professional Markdown.

---

## Example Usage

```
1. Double-click run.bat
2. Enter: C:\Users\Me\Projects\MyApp
3. Select: 1 (Normal Mode)
4. Wait 10-30 seconds
5. Open: C:\Users\Me\Projects\MyApp\docs\
```

---

## Why This Works (Technical Note)

This folder is **self-contained**:
- `forge.exe` is a pre-built binary (no compiler needed)
- `run.bat` is a portable script (no PATH modification)
- Everything runs locally (no internet required after download)

You don't need Go, npm, Python, or any runtime. Just double-click and go.

---

## Roadmap

### v1.0 (Current)
✅ Portable, zero-install runner  
✅ Windows batch script  
✅ Normal and Rage modes  

### v1.1 (Coming Soon)
🔜 One-command installer: `curl | sh`  
🔜 macOS/Linux native support  
🔜 Auto-update mechanism  

### v2.0 (Future)
🔮 Desktop GUI app  
🔮 VS Code extension  
🔮 Live documentation preview  

---

## Troubleshooting

**Problem**: "forge.exe not found"  
**Solution**: Make sure `forge.exe` is in the same folder as `run.bat`.

**Problem**: "Path not found"  
**Solution**: Check that you entered the correct full path to your project. Use absolute paths like `C:\Projects\MyApp`, not relative paths.

**Problem**: "Permission denied"  
**Solution**: Run `run.bat` as Administrator (right-click → Run as Administrator).

**Problem**: Documentation seems incomplete  
**Solution**: Try Rage Mode for more detailed analysis.

---

## FAQ

**Q: Do I need to install Go?**  
A: No. `forge.exe` is a standalone binary.

**Q: Do I need to add DOCFORGE to my PATH?**  
A: No. Just keep this folder anywhere and run `run.bat` when needed.

**Q: Can I use this for any programming language?**  
A: Yes. DOCFORGE supports Go, Python, JavaScript, TypeScript, Java, Rust, and more.

**Q: Does this work on macOS or Linux?**  
A: Not yet. v1.0 is Windows-only. macOS/Linux support is coming in v1.1. (You can still run `./forge docs` directly if you're comfortable with the terminal.)

**Q: Is my code sent anywhere?**  
A: No. DOCFORGE runs 100% locally. Your code never leaves your machine.

**Q: Can I customize the documentation?**  
A: The generated Markdown files are fully editable. Customize them as needed.

---

## Need Help?

- **GitHub Issues**: [github.com/yourname/docforge/issues](https://github.com)
- **Discussions**: [github.com/yourname/docforge/discussions](https://github.com)

---

## Demo Project Included

Want to see DOCFORGE in action before using it on your own project?

Try it on the included `demo-project/` folder:
1. Run `run.bat`
2. Enter path: `<this-folder>\demo-project`
3. Select Normal Mode
4. Check `demo-project\docs\` for results

---

**Made with 🔥 by the DOCFORGE team**

*Documentation forged from real code.*
