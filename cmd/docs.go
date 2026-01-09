package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/docforge/docforge/internal/generator"
	"github.com/docforge/docforge/internal/scanner"
	"github.com/spf13/cobra"
)

var docsCmd = &cobra.Command{
	Use:   "docs",
	Short: "Generate documentation",
	Long: `Generates production-grade documentation based on scan results:
- README.md
- ARCHITECTURE.md
- ENV.md
- ONBOARDING.md

Use --rage flag for aggressive senior-dev style warnings and red flags.`,
	RunE: runDocs,
}

func init() {
	rootCmd.AddCommand(docsCmd)
	docsCmd.Flags().Bool("rage", false, "enable aggressive senior-dev style output")
	docsCmd.Flags().StringP("output", "o", "", "output directory (overrides config)")
}

func runDocs(cmd *cobra.Command, args []string) error {
	fmt.Println("📝 Generating documentation...")

	// Load config
	config, err := loadConfig("forge.config.json")
	if err != nil {
		return fmt.Errorf("config not found. Run 'forge init' first: %w", err)
	}

	if !config.Scanned {
		return fmt.Errorf("project not scanned yet. Run 'forge scan' first")
	}

	// Load scan result
	scanResult, err := loadScanResult()
	if err != nil {
		return fmt.Errorf("scan result not found. Run 'forge scan' first: %w", err)
	}

	// Get flags
	rageMode, _ := cmd.Flags().GetBool("rage")
	outputDir, _ := cmd.Flags().GetString("output")
	if outputDir == "" {
		outputDir = config.OutputDir
	}

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Initialize generator
	gen := generator.NewGenerator(scanResult, config.ProjectName, rageMode)

	fmt.Println("📄 Generating files...")

	// Generate README
	if err := gen.GenerateReadme(outputDir); err != nil {
		return fmt.Errorf("failed to generate README: %w", err)
	}
	fmt.Println("   ✓ README.md")

	// Generate ARCHITECTURE
	if err := gen.GenerateArchitecture(outputDir); err != nil {
		return fmt.Errorf("failed to generate ARCHITECTURE: %w", err)
	}
	fmt.Println("   ✓ ARCHITECTURE.md")

	// Generate ENV
	if scanResult.HasEnvFile {
		if err := gen.GenerateEnv(outputDir); err != nil {
			return fmt.Errorf("failed to generate ENV: %w", err)
		}
		fmt.Println("   ✓ ENV.md")
	}

	// Generate ONBOARDING
	if err := gen.GenerateOnboarding(outputDir); err != nil {
		return fmt.Errorf("failed to generate ONBOARDING: %w", err)
	}
	fmt.Println("   ✓ ONBOARDING.md")

	fmt.Println("\n✅ Documentation generated successfully!")
	fmt.Printf("   Output directory: %s\n", outputDir)

	if rageMode {
		fmt.Println("\n🔥 RAGE MODE: Documentation includes senior dev warnings and red flags")
	}

	return nil
}

func loadScanResult() (*scanner.ScanResult, error) {
	data, err := os.ReadFile(".forge.scan.json")
	if err != nil {
		return nil, err
	}

	var result scanner.ScanResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
