package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"nino-cli/internal/config"
)

func newServiceCmd(name string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name + " [value]",
		Short: "Set or show the " + config.Label(name) + " environment variable",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, path, err := config.Load()
			if err != nil {
				return err
			}
			if len(args) == 0 {
				printOne(cfg, name)
				return nil
			}
			value := strings.Join(args, " ")
			config.Set(&cfg, name, value)
			if err := config.Save(cfg, path); err != nil {
				return err
			}
			printOne(cfg, name)
			return nil
		},
	}
	return cmd
}

func init() {
	for _, svc := range config.Services() {
		if svc == "neon" {
			continue // registered in neon.go with extra subcommands
		}
		rootCmd.AddCommand(newServiceCmd(svc))
	}
}