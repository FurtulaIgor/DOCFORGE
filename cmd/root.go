package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "forge",
	Short: "DOCFORGE - Automatic documentation generator for code repositories",
	Long: `DOCFORGE is a CLI-first developer tool that scans real code repositories 
and automatically generates production-grade documentation.

Analyze your codebase and create professional documentation in seconds.`,
	Version: "0.1.0",
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	// Global flags can be added here
	rootCmd.PersistentFlags().StringP("config", "c", "forge.config.json", "config file path")
}
