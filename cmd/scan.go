package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/docforge/docforge/internal/scanner"
	"github.com/spf13/cobra"
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Analyze repository structure",
	Long: `Scans the current directory to detect project type, dependencies, 
Docker configuration, environment variables, and folder structure.

Results are saved to the configuration file for documentation generation.`,
	RunE: runScan,
}

func init() {
	rootCmd.AddCommand(scanCmd)
	scanCmd.Flags().StringP("path", "p", ".", "path to scan (defaults to current directory)")
}

func runScan(cmd *cobra.Command, args []string) error {
	fmt.Println("🔍 Scanning repository...")

	// Load config
	configPath := "forge.config.json"
	config, err := loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config. Run 'forge init' first: %w", err)
	}

	scanPath, _ := cmd.Flags().GetString("path")

	// Initialize scanner
	s := scanner.NewScanner(scanPath, config.ExcludeDirs)

	// Perform scan
	result, err := s.Scan()
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	// Update config with scan results
	config.ProjectType = result.ProjectType
	config.Scanned = true

	// Save updated config
	if err := saveConfig(configPath, config); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Display results
	fmt.Println("✅ Scan complete!")
	fmt.Println("\n📊 Project Analysis:")
	fmt.Printf("   Type: %s\n", result.ProjectType)
	fmt.Printf("   Files detected: %d\n", result.TotalFiles)
	fmt.Printf("   Directories scanned: %d\n", result.TotalDirs)

	if len(result.Dependencies) > 0 {
		fmt.Printf("\n📦 Dependencies found:\n")
		for name, version := range result.Dependencies {
			fmt.Printf("   - %s: %s\n", name, version)
		}
	}

	if result.HasDocker {
		fmt.Println("\n🐳 Docker: Detected")
	}

	if result.HasEnvFile {
		fmt.Println("🔐 Environment: .env.example found")
	}

	fmt.Println("\n💡 Next step: Run 'forge docs' to generate documentation")

	// Save scan result for docs command
	return saveScanResult(result)
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func saveConfig(path string, config *Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func saveScanResult(result *scanner.ScanResult) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(".forge.scan.json", data, 0644)
}
