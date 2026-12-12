package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"nino-cli/internal/config"
)

var showCmd = &cobra.Command{
	Use:     "show [service]",
	Aliases: []string{"get", "list", "display", "ls", "status", "print", "envs", "tampil", "lihat", "tampilkan", "showenv", "printenv"},
	Short:   "Display stored environment variables",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _, err := config.Load()
		if err != nil {
			return err
		}
		if len(args) == 0 {
			printAll(cfg)
			return nil
		}
		svc := config.NormalizeService(args[0])
		if svc == "" {
			return fmt.Errorf("unknown service: %s", args[0])
		}
		printOne(cfg, svc)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}