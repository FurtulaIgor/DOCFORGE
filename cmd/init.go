package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Config represents the forge configuration
type Config struct {
	ProjectName string   `json:"project_name"`
	ProjectType string   `json:"project_type"`
	OutputDir   string   `json:"output_dir"`
	Scanned     bool     `json:"scanned"`
	ExcludeDirs []string `json:"exclude_dirs"`
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize DOCFORGE configuration",
	Long:  `Creates a forge.config.json file in the current directory with default settings.`,
	RunE:  runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().StringP("name", "n", "", "project name (defaults to directory name)")
	initCmd.Flags().StringP("output", "o", "docs", "output directory for generated documentation")
}

func runInit(cmd *cobra.Command, args []string) error {
	fmt.Println("🔨 Initializing DOCFORGE configuration...")

	// Get current directory name as default project name
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	projectName, _ := cmd.Flags().GetString("name")
	if projectName == "" {
		projectName = getCwdName(cwd)
	}

	outputDir, _ := cmd.Flags().GetString("output")

	// Create default config
	config := Config{
		ProjectName: projectName,
		ProjectType: "unknown", // Will be detected during scan
		OutputDir:   outputDir,
		Scanned:     false,
		ExcludeDirs: []string{"node_modules", "vendor", ".git", "dist", "build"},
	}

	// Check if config already exists
	configPath := "forge.config.json"
	if _, err := os.Stat(configPath); err == nil {
		fmt.Println("⚠️  forge.config.json already exists. Overwriting...")
	}

	// Write config file
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	fmt.Println("✅ Configuration initialized successfully!")
	fmt.Printf("   Config file: %s\n", configPath)
	fmt.Printf("   Project: %s\n", projectName)
	fmt.Printf("   Output dir: %s\n", outputDir)
	fmt.Println("\n💡 Next step: Run 'forge scan' to analyze your repository")

	return nil
}

func getCwdName(path string) string {
	// Extract directory name from path
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[i+1:]
		}
	}
	return path
}
