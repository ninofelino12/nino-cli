package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"nino-cli/internal/config"
)

const defaultBackupFile = ".nino-cli.backup.json"

var backupCmd = &cobra.Command{
	Use:     "backup [file]",
	Aliases: []string{"export", "dump", "snapshot", "save-backup"},
	Short:   "Backup environment variables to a file",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, _, err := config.Load()
		if err != nil {
			return err
		}
		path := defaultBackupFile
		if len(args) > 0 && args[0] != "" {
			path = args[0]
		}
		data, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			return err
		}
		fmt.Printf("Backup saved to %s\n", path)
		return nil
	},
}

var restoreCmd = &cobra.Command{
	Use:     "restore [file]",
	Aliases: []string{"import", "load", "recover", "rollback"},
	Short:   "Restore environment variables from a backup file",
	RunE: func(cmd *cobra.Command, args []string) error {
		path := defaultBackupFile
		if len(args) > 0 && args[0] != "" {
			path = args[0]
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("cannot read backup file %s: %w", path, err)
		}
		var cfg config.Config
		if err := json.Unmarshal(data, &cfg); err != nil {
			return fmt.Errorf("invalid backup file %s: %w", path, err)
		}
		_, savePath, err := config.Load()
		if err != nil {
			return err
		}
		if err := config.Save(cfg, savePath); err != nil {
			return err
		}
		fmt.Printf("Restored from %s\n", path)
		printAll(cfg)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(backupCmd)
	rootCmd.AddCommand(restoreCmd)
}