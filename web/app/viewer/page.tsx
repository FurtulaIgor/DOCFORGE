"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { DocTabs } from "@/components/DocTabs"
import { ArrowLeft } from "lucide-react"

interface DocFiles {
  readme?: string
  architecture?: string
  environment?: string
  onboarding?: string
}

export default function Viewer() {
  const router = useRouter()
  const [docs, setDocs] = useState<DocFiles | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const loadDocs = () => {
      try {
        // Try to load from sessionStorage first (from generate flow)
        const storedDocs = sessionStorage.getItem("docforge-docs")
        if (storedDocs) {
          setDocs(JSON.parse(storedDocs))
          setLoading(false)
          return
        }

        // Fallback: try to load from API (legacy flow)
        loadDocsFromApi()
      } catch (err) {
        setError(err instanceof Error ? err.message : "An error occurred")
        setLoading(false)
      }
    }

    const loadDocsFromApi = async () => {
      try {
        const response = await fetch("/api/docs")
        const data = await response.json()

        if (!response.ok) {
          throw new Error(data.error || "Failed to load documentation")
        }

        setDocs(data)
      } catch (err) {
        setError(err instanceof Error ? err.message : "An error occurred")
      } finally {
        setLoading(false)
      }
    }

    loadDocs()
  }, [])

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="text-center space-y-4">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary mx-auto"></div>
          <p className="text-muted-foreground">Loading documentation...</p>
        </div>
      </div>
    )
  }

  if (error || !docs) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="max-w-md w-full px-6">
          <div className="bg-card border border-border rounded-lg p-8 text-center space-y-4">
            <h2 className="text-2xl font-bold text-destructive">Error</h2>
            <p className="text-muted-foreground">
              {error || "No documentation found. Please generate documentation first."}
            </p>
            <button
              onClick={() => router.push("/")}
              className="w-full bg-primary hover:bg-primary/90 text-primary-foreground font-semibold py-3 px-6 rounded-lg transition-colors"
            >
              Back to Home
            </button>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen bg-background">
      {/* Header */}
      <header className="border-b border-border bg-card">
        <div className="container mx-auto px-6 py-4 flex items-center justify-between">
          <div className="flex items-center space-x-4">
            <button
              onClick={() => router.push("/")}
              className="flex items-center space-x-2 text-muted-foreground hover:text-foreground transition-colors"
            >
              <ArrowLeft className="h-4 w-4" />
              <span>Back</span>
            </button>
            <div className="h-6 w-px bg-border"></div>
            <h1 className="text-xl font-bold bg-gradient-to-r from-primary to-purple-400 bg-clip-text text-transparent">
              DOCFORGE
            </h1>
          </div>
          <button
            onClick={() => {
              sessionStorage.removeItem("docforge-docs")
              router.push("/")
            }}
            className="bg-primary hover:bg-primary/90 text-primary-foreground text-sm font-semibold py-2 px-4 rounded-lg transition-colors"
          >
            Regenerate
          </button>
        </div>
      </header>

      {/* Content */}
      <main className="container mx-auto px-6 py-8">
        <DocTabs docs={docs} />
      </main>
    </div>
  )
}
