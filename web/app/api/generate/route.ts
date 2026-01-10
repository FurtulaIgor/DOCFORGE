import { NextRequest, NextResponse } from "next/server"
import { exec } from "child_process"
import { promisify } from "util"
import path from "path"
import fs from "fs/promises"

const execAsync = promisify(exec)

export async function POST(request: NextRequest) {
  try {
    const { projectPath, mode } = await request.json()

    // Validate inputs
    if (!projectPath) {
      return NextResponse.json(
        { error: "Project path is required" },
        { status: 400 }
      )
    }

    // Validate project path exists
    try {
      const stats = await fs.stat(projectPath)
      if (!stats.isDirectory()) {
        return NextResponse.json(
          { error: "Project path must be a directory" },
          { status: 400 }
        )
      }
    } catch {
      return NextResponse.json(
        { error: "Project path does not exist" },
        { status: 400 }
      )
    }

    // Determine the path to the forge executable
    // Assumes the web folder is inside the DOCFORGE project
    const repoRoot = path.resolve(process.cwd(), "..")
    const forgeExecutable = process.platform === "win32" ? "forge.exe" : "./forge"
    const forgePath = path.join(repoRoot, forgeExecutable)

    // Check if forge.exe exists
    try {
      await fs.access(forgePath)
    } catch {
      return NextResponse.json(
        { error: "DOCFORGE executable not found" },
        { status: 500 }
      )
    }

    // Step 1: Check if initialization is needed
    const configPath = path.join(projectPath, "forge.config.json")
    let needsInit = false
    
    try {
      await fs.access(configPath)
    } catch {
      needsInit = true
    }

    if (needsInit) {
      console.log("First-time setup detected. Initializing project...")
      try {
        await execAsync(`"${forgePath}" init`, {
          cwd: projectPath,
          timeout: 30000,
        })
      } catch (error) {
        console.warn("Init warning:", error)
        // Continue even if init has issues
      }
    }

    // Step 2: Always scan the project
    console.log("Scanning project structure...")
    try {
      await execAsync(`"${forgePath}" scan`, {
        cwd: projectPath,
        timeout: 60000,
      })
    } catch (error) {
      console.warn("Scan warning:", error)
      // Continue even if scan has issues
    }

    // Step 3: Generate documentation
    const rageMode = mode === "rage"
    const docsCommand = rageMode
      ? `"${forgePath}" docs --rage`
      : `"${forgePath}" docs`

    console.log(`Generating documentation (${mode} mode)...`)
    await execAsync(docsCommand, {
      cwd: projectPath,
      timeout: 120000, // 2 minute timeout for docs generation
    })

    // Step 4: Read generated documentation files
    const docsPath = path.join(projectPath, "docs")
    const docs: {
      readme?: string
      architecture?: string
      environment?: string
      onboarding?: string
    } = {}

    const files = [
      { key: "readme" as const, filename: "README.md" },
      { key: "architecture" as const, filename: "ARCHITECTURE.md" },
      { key: "environment" as const, filename: "ENV.md" },
      { key: "onboarding" as const, filename: "ONBOARDING.md" },
    ]

    await Promise.all(
      files.map(async ({ key, filename }) => {
        try {
          const filePath = path.join(docsPath, filename)
          const content = await fs.readFile(filePath, "utf-8")
          docs[key] = content
        } catch {
          // File doesn't exist, leave undefined
          docs[key] = undefined
        }
      })
    )

    return NextResponse.json({
      success: true,
      message: "Documentation generated successfully",
      docs,
    })
  } catch (error: any) {
    console.error("Generation error:", error)
    
    return NextResponse.json(
      {
        error: "Failed to generate documentation",
        details: error.message || "An unexpected error occurred",
      },
      { status: 500 }
    )
  }
}
