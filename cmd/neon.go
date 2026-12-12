package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"nino-cli/internal/config"
	"nino-cli/internal/neon"
)

var neonDSNFlag string
var neonOneToManySchema string

var neonCmd = &cobra.Command{
	Use:   "neon [value]",
	Short: "Manage Neon env or inspect a Neon database",
	Long:  "Set/show the Neon environment variable, or inspect schema/tables/one-to-many relationships.",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, path, err := config.Load()
		if err != nil {
			return err
		}
		if len(args) == 0 {
			printOne(cfg, "neon")
			return nil
		}
		// Guard: never treat a registered subcommand/alias as a value to store.
		known := map[string]bool{
			"schema": true, "tables": true, "onetomany": true,
			"one-to-many": true, "o2m": true, "relations": true,
			"foreign-keys": true, "fk": true,
		}
		if known[args[0]] {
			return fmt.Errorf("%q is a subcommand; run 'nino-cli neon %s --help' for usage", args[0], args[0])
		}
		value := strings.Join(args, " ")
		config.Set(&cfg, "neon", value)
		if err := config.Save(cfg, path); err != nil {
			return err
		}
		printOne(cfg, "neon")
		return nil
	},
}

var neonSchemaCmd = &cobra.Command{
	Use:   "schema",
	Short: "Show Neon database schemas",
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := neon.Open(resolveNeonDSN())
		if err != nil {
			return err
		}
		defer db.Close()
		schemas, err := neon.ListSchemas(db)
		if err != nil {
			return err
		}
		fmt.Println("Schemas:")
		for _, s := range schemas {
			fmt.Printf("  - %s\n", s)
		}
		return nil
	},
}

var neonTablesCmd = &cobra.Command{
	Use:   "tables [schema]",
	Short: "List Neon database tables",
	RunE: func(cmd *cobra.Command, args []string) error {
		schema := "public"
		if len(args) > 0 {
			schema = args[0]
		}
		db, err := neon.Open(resolveNeonDSN())
		if err != nil {
			return err
		}
		defer db.Close()
		tables, err := neon.ListTables(db, schema)
		if err != nil {
			return err
		}
		fmt.Printf("Tables in schema %q:\n", schema)
		for _, t := range tables {
			fmt.Printf("  - %s\n", t)
		}
		return nil
	},
}

var neonOneToManyCmd = &cobra.Command{
	Use:     "onetomany [schema]",
	Aliases: []string{"one-to-many", "o2m", "relations", "foreign-keys", "fk"},
	Short:   "List one-to-many relationships (foreign keys)",
	RunE: func(cmd *cobra.Command, args []string) error {
		schema := "public"
		if neonOneToManySchema != "" {
			schema = neonOneToManySchema
		}
		if len(args) > 0 {
			schema = args[0]
		}
		db, err := neon.Open(resolveNeonDSN())
		if err != nil {
			return err
		}
		defer db.Close()
		fks, err := neon.ListForeignKeys(db, schema)
		if err != nil {
			return err
		}
		fmt.Printf("One-to-many relationships in schema %q:\n", schema)
		if len(fks) == 0 {
			fmt.Println("  (none)")
			return nil
		}
		for _, fk := range fks {
			fmt.Printf("  %s (1) -> %s (many) via %s.%s\n", fk.ParentTable, fk.ChildTable, fk.ChildTable, fk.ChildColumn)
		}
		return nil
	},
}

func resolveNeonDSN() string {
	if neonDSNFlag != "" {
		return neonDSNFlag
	}
	if env := os.Getenv("NEON_DATABASE_URL"); env != "" {
		return env
	}
	if env := os.Getenv("DATABASE_URL"); env != "" {
		return env
	}
	// Fall back to a .env file in the current directory.
	if env := dotenvValue("NEON_DATABASE_URL"); env != "" {
		return env
	}
	if env := dotenvValue("DATABASE_URL"); env != "" {
		return env
	}
	// Introspection uses DSN from env/.env only, not stored config.
	return ""
}

func dotenvValue(key string) string {
	data, err := os.ReadFile(".env")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.Index(line, "="); idx >= 0 {
			k := strings.TrimSpace(line[:idx])
			v := strings.TrimSpace(line[idx+1:])
			v = strings.Trim(v, "\"'")
			if k == key {
				return v
			}
		}
	}
	return ""
}

func init() {
	neonCmd.PersistentFlags().StringVar(&neonDSNFlag, "dsn", "", "Neon database URL (overrides stored env)")
	neonOneToManyCmd.Flags().StringVar(&neonOneToManySchema, "schema", "", "Schema to inspect (default public)")
	neonCmd.AddCommand(neonSchemaCmd)
	neonCmd.AddCommand(neonTablesCmd)
	neonCmd.AddCommand(neonOneToManyCmd)
	rootCmd.AddCommand(neonCmd)
}