package cmd

import (
	"github.com/spf13/cobra"

	"nino-cli/internal/config"
)

var envCmd = &cobra.Command{
	Use:     "env",
	Aliases: []string{"environment"},
	Short:   "Manage environment variables",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, _, _ := config.Load()
		printAll(cfg)
	},
}

var envSetCmd = &cobra.Command{
	Use:   "set [service value]...",
	Short: "Set environment variables",
	RunE:  setCmd.RunE,
}

var envShowCmd = &cobra.Command{
	Use:     "show [service]",
	Aliases: []string{"get", "list", "display"},
	Short:   "Display environment variables",
	RunE:    showCmd.RunE,
}

func init() {
	envSetCmd.Flags().StringVarP(&setNeonFlag, "neon", "n", "", "Neon environment value")
	envSetCmd.Flags().StringVarP(&setFirebaseFlag, "firebase", "f", "", "Firebase environment value")
	envSetCmd.Flags().StringVarP(&setGeminiFlag, "gemini", "g", "", "Gemini environment value")
	envCmd.AddCommand(envSetCmd)
	envCmd.AddCommand(envShowCmd)
	rootCmd.AddCommand(envCmd)
}