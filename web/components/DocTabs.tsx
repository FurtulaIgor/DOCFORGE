"use client"

import { useState } from "react"
import ReactMarkdown from "react-markdown"
import remarkGfm from "remark-gfm"
import { Copy, Download, Check } from "lucide-react"
import * as Tabs from "@radix-ui/react-tabs"

interface DocTabsProps {
  docs: {
    readme?: string
    architecture?: string
    environment?: string
    onboarding?: string
  }
}

type TabValue = "readme" | "architecture" | "environment" | "onboarding"

interface TabConfig {
  value: TabValue
  label: string
  content?: string
  filename: string
}

export function DocTabs({ docs }: DocTabsProps) {
  const [activeTab, setActiveTab] = useState<TabValue>("readme")
  const [copied, setCopied] = useState(false)

  const tabs: TabConfig[] = [
    {
      value: "readme",
      label: "README",
      content: docs.readme,
      filename: "README.md",
    },
    {
      value: "architecture",
      label: "Architecture",
      content: docs.architecture,
      filename: "ARCHITECTURE.md",
    },
    {
      value: "environment",
      label: "Environment",
      content: docs.environment,
      filename: "ENV.md",
    },
    {
      value: "onboarding",
      label: "Onboarding",
      content: docs.onboarding,
      filename: "ONBOARDING.md",
    },
  ]

  const activeContent =
    tabs.find((tab) => tab.value === activeTab)?.content || ""
  const activeFilename =
    tabs.find((tab) => tab.value === activeTab)?.filename || ""

  const handleCopy = async () => {
    await navigator.clipboard.writeText(activeContent)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  const handleDownload = () => {
    const blob = new Blob([activeContent], { type: "text/markdown" })
    const url = URL.createObjectURL(blob)
    const a = document.createElement("a")
    a.href = url
    a.download = activeFilename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  }

  return (
    <Tabs.Root value={activeTab} onValueChange={(v) => setActiveTab(v as TabValue)}>
      <div className="bg-card border border-border rounded-lg overflow-hidden">
        {/* Tab List */}
        <Tabs.List className="flex border-b border-border bg-secondary/50">
          {tabs.map((tab) => (
            <Tabs.Trigger
              key={tab.value}
              value={tab.value}
              disabled={!tab.content}
              className="flex-1 px-6 py-4 text-sm font-medium transition-colors data-[state=active]:bg-card data-[state=active]:text-foreground data-[state=inactive]:text-muted-foreground hover:text-foreground disabled:opacity-40 disabled:cursor-not-allowed border-b-2 border-transparent data-[state=active]:border-primary"
            >
              {tab.label}
            </Tabs.Trigger>
          ))}
        </Tabs.List>

        {/* Content Area */}
        {tabs.map((tab) => (
          <Tabs.Content key={tab.value} value={tab.value}>
            {tab.content ? (
              <div>
                {/* Action Buttons */}
                <div className="flex items-center justify-end space-x-2 px-6 py-3 border-b border-border bg-secondary/30">
                  <button
                    onClick={handleCopy}
                    className="flex items-center space-x-2 px-4 py-2 text-sm font-medium bg-secondary hover:bg-secondary/80 rounded-md transition-colors"
                  >
                    {copied ? (
                      <>
                        <Check className="h-4 w-4" />
                        <span>Copied!</span>
                      </>
                    ) : (
                      <>
                        <Copy className="h-4 w-4" />
                        <span>Copy</span>
                      </>
                    )}
                  </button>
                  <button
                    onClick={handleDownload}
                    className="flex items-center space-x-2 px-4 py-2 text-sm font-medium bg-secondary hover:bg-secondary/80 rounded-md transition-colors"
                  >
                    <Download className="h-4 w-4" />
                    <span>Download</span>
                  </button>
                </div>

                {/* Markdown Content */}
                <div className="px-6 py-6 max-w-4xl mx-auto">
                  <div className="markdown-content">
                    <ReactMarkdown remarkPlugins={[remarkGfm]}>
                      {tab.content}
                    </ReactMarkdown>
                  </div>
                </div>
              </div>
            ) : (
              <div className="px-6 py-16 text-center">
                <p className="text-muted-foreground text-lg">
                  Not generated for this project
                </p>
              </div>
            )}
          </Tabs.Content>
        ))}
      </div>
    </Tabs.Root>
  )
}
