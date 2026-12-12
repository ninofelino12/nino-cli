package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"nino-cli/internal/config"
)

var rootCmd = &cobra.Command{
	Use:   "nino-cli",
	Short: "Nino CLI for managing Neon, Firebase, and Gemini environment variables",
	Long:  "Nino CLI stores and displays environment variables for Neon, Firebase, and Gemini.",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, _, _ := config.Load()
		printAll(cfg)
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func printAll(cfg config.Config) {
	for _, s := range config.Services() {
		val := config.Get(cfg, s)
		if val == "" {
			val = "(not set)"
		}
		fmt.Printf("%s: %s\n", config.Label(s), val)
	}
}

func printOne(cfg config.Config, service string) {
	val := config.Get(cfg, service)
	if val == "" {
		val = "(not set)"
	}
	fmt.Printf("%s: %s\n", config.Label(service), val)
}