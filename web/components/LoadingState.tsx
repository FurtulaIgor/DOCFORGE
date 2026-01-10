interface LoadingStateProps {
  rageMode?: boolean
}

export function LoadingState({ rageMode = false }: LoadingStateProps) {
  return (
    <main className="min-h-screen flex items-center justify-center bg-gradient-to-br from-background via-background to-secondary">
      <div className="max-w-md w-full px-6">
        <div className="bg-card border border-border rounded-lg p-8 text-center space-y-6">
          {/* Animated Icon */}
          <div className="relative mx-auto h-24 w-24">
            <div className="absolute inset-0 rounded-full bg-primary/20 animate-ping"></div>
            <div className="relative flex items-center justify-center h-full">
              <span className="text-5xl animate-pulse">
                {rageMode ? "🔥" : "⚒️"}
              </span>
            </div>
          </div>

          {/* Text */}
          <div className="space-y-2">
            <h2 className="text-2xl font-bold">
              {rageMode ? "Forging with RAGE..." : "Forging documentation..."}
            </h2>
            <p className="text-muted-foreground">
              {rageMode
                ? "Analyzing every detail of your codebase. This may take a moment."
                : "Analyzing your codebase and generating documentation."}
            </p>
          </div>

          {/* Progress indicator */}
          <div className="w-full bg-secondary rounded-full h-2 overflow-hidden">
            <div className="h-full bg-gradient-to-r from-primary to-purple-400 animate-pulse"></div>
          </div>
        </div>
      </div>
    </main>
  )
}
