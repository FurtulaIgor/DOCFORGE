# Forge UI

Lightweight web interface for DOCFORGE - Documentation forged from real code.

## Quick Start

```bash
# Install dependencies
npm install

# Run development server
npm run dev
```

Open [http://localhost:3000](http://localhost:3000) in your browser.

## How It Works

1. **Generate**: Click "Generate Documentation" (optionally enable Rage Mode 🔥)
2. **Wait**: The CLI processes your codebase
3. **View**: Browse the generated documentation in a clean, tabbed interface

## Architecture

- **Frontend**: Next.js 14 (App Router), React, TypeScript, Tailwind CSS
- **Backend**: API routes that call the DOCFORGE CLI
- **Data**: Reads markdown files from `../docs/` directory

## Deployment

```bash
# Build for production
npm run build

# Start production server
npm start
```

## Requirements

- Node.js 18+
- DOCFORGE CLI built and available in parent directory
