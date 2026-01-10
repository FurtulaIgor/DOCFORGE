import fs from "fs/promises"
import path from "path"

export interface DocFiles {
  readme?: string
  architecture?: string
  environment?: string
  onboarding?: string
}

export async function readDocs(): Promise<DocFiles> {
  // Assumes the web folder is inside the DOCFORGE project
  const projectRoot = path.resolve(process.cwd(), "..")
  const docsPath = path.join(projectRoot, "docs")

  const docs: DocFiles = {}

  try {
    // Check if docs directory exists
    await fs.access(docsPath)
  } catch {
    throw new Error("Documentation folder not found. Please generate documentation first.")
  }

  // Read each file if it exists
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
        // File doesn't exist, skip it
        docs[key] = undefined
      }
    })
  )

  // Check if at least one file was read
  if (Object.values(docs).every((val) => val === undefined)) {
    throw new Error("No documentation files found. Please generate documentation first.")
  }

  return docs
}
