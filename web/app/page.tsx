"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"
import { RageToggle } from "@/components/RageToggle"
import { LoadingState } from "@/components/LoadingState"
import { FolderOpen } from "lucide-react"

export default function Home() {
  const router = useRouter()
  const [projectPath, setProjectPath] = useState("")
  const [rageMode, setRageMode] = useState(false)
  const [generating, setGenerating] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const handleGenerate = async () => {
    if (!projectPath.trim()) {
      setError("Please enter a project path")
      return
    }

    setGenerating(true)
    setError(null)

    try {
      const response = await fetch("/api/generate", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          projectPath: projectPath.trim(),
          mode: rageMode ? "rage" : "normal",
        }),
      })

      const data = await response.json()

      if (!response.ok) {
        throw new Error(data.error || "Failed to generate documentation")
      }

      // Store docs in sessionStorage for the viewer
      if (data.docs) {
        sessionStorage.setItem("docforge-docs", JSON.stringify(data.docs))
      }

      // Redirect to viewer
      router.push("/viewer")
    } catch (err) {
      setError(err instanceof Error ? err.message : "An error occurred")
    } finally {
      setGenerating(false)
    }
  }

  if (generating) {
    return <LoadingState rageMode={rageMode} />
  }

  return (
    <main className="min-h-screen flex items-center justify-center bg-gradient-to-br from-background via-background to-secondary">
      <div className="max-w-2xl w-full px-6">
        <div className="text-center space-y-8">
          {/* Logo/Title */}
          <div className="space-y-4">
            <h1 className="text-6xl font-bold tracking-tight bg-gradient-to-r from-primary via-purple-400 to-primary bg-clip-text text-transparent">
              DOCFORGE
            </h1>
            <p className="text-xl text-muted-foreground">
              Documentation forged from real code.
            </p>
          </div>

          {/* Controls */}
          <div className="space-y-6 bg-card border border-border rounded-lg p-8">
            {/* Project Path Input */}
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground block text-left">
                Project Path
              </label>
              <div className="relative">
                <FolderOpen className="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-muted-foreground" />
                <input
                  type="text"
                  value={projectPath}
                  onChange={(e) => setProjectPath(e.target.value)}
                  placeholder="C:\Users\YourName\Projects\MyApp"
                  className="w-full pl-11 pr-4 py-3 bg-secondary border border-border rounded-lg text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary focus:border-transparent"
                />
              </div>
              <p className="text-xs text-muted-foreground text-left">
                Enter the full path to the project you want to document
              </p>
            </div>

            {/* Rage Mode Toggle */}
            <RageToggle enabled={rageMode} onChange={setRageMode} />

            {/* Generate Button */}
            <button
              onClick={handleGenerate}
              disabled={generating || !projectPath.trim()}
              className="w-full bg-primary hover:bg-primary/90 text-primary-foreground font-semibold py-4 px-6 rounded-lg transition-all duration-200 transform hover:scale-105 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:scale-100"
            >
              Generate Documentation
            </button>

            {/* Error Message */}
            {error && (
              <div className="bg-destructive/10 border border-destructive/50 text-destructive px-4 py-3 rounded-lg">
                <p className="text-sm">{error}</p>
              </div>
            )}
          </div>

          {/* Info */}
          <div className="text-sm text-muted-foreground space-y-2">
            <p>
              DOCFORGE analyzes your codebase and generates comprehensive
              documentation.
            </p>
            <p className="text-xs">
              Generated files: README.md, ARCHITECTURE.md, ENV.md, ONBOARDING.md
            </p>
          </div>
        </div>
      </div>
    </main>
  )
}
