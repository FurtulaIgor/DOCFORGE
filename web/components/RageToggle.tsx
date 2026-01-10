interface RageToggleProps {
  enabled: boolean
  onChange: (enabled: boolean) => void
}

export function RageToggle({ enabled, onChange }: RageToggleProps) {
  return (
    <button
      onClick={() => onChange(!enabled)}
      className={`w-full flex items-center justify-between rounded-lg p-4 transition-all duration-200 cursor-pointer group ${
        enabled
          ? "bg-primary/10 border-2 border-primary shadow-lg shadow-primary/20"
          : "bg-secondary border-2 border-dashed border-border hover:border-primary/50 hover:bg-secondary/80"
      }`}
    >
      <div className="flex-1 text-left">
        <div className="flex items-center space-x-2">
          <span className="text-lg font-semibold">Rage Mode</span>
          <span
            className={`text-2xl transition-transform duration-300 ${
              enabled ? "animate-pulse scale-110" : "grayscale opacity-60 group-hover:opacity-100 group-hover:grayscale-0"
            }`}
          >
            🔥
          </span>
        </div>
        <p className="text-sm text-muted-foreground mt-1">
          {enabled
            ? "Rage Mode enabled — exhaustive, no mercy."
            : "Click to enable aggressive documentation mode"}
        </p>
      </div>
      <div
        className={`relative inline-flex h-8 w-14 items-center rounded-full transition-colors duration-200 flex-shrink-0 ml-4 ${
          enabled ? "bg-primary" : "bg-muted group-hover:bg-muted-foreground/20"
        }`}
      >
        <span
          className={`inline-block h-6 w-6 transform rounded-full bg-white transition-all duration-200 shadow-md ${
            enabled ? "translate-x-7 scale-110" : "translate-x-1"
          }`}
        />
      </div>
    </button>
  )
}
