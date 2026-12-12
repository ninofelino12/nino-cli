package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"nino-cli/internal/config"
)

var (
	setNeonFlag     string
	setFirebaseFlag string
	setGeminiFlag   string
)

var setCmd = &cobra.Command{
	Use:     "set [service value]...",
	Aliases: []string{"add", "input", "put", "create", "update", "config", "configure", "save", "insert", "tambah", "masukkan", "setenv"},
	Short:   "Set environment variables for Neon, Firebase, or Gemini",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, path, err := config.Load()
		if err != nil {
			return err
		}

		changed := false

		if setNeonFlag != "" {
			config.Set(&cfg, "neon", setNeonFlag)
			changed = true
		}
		if setFirebaseFlag != "" {
			config.Set(&cfg, "firebase", setFirebaseFlag)
			changed = true
		}
		if setGeminiFlag != "" {
			config.Set(&cfg, "gemini", setGeminiFlag)
			changed = true
		}

		// args: service value pairs, or service=value
		i := 0
		for i < len(args) {
			arg := args[i]
			if strings.Contains(arg, "=") {
				parts := strings.SplitN(arg, "=", 2)
				svc := config.NormalizeService(parts[0])
				if svc == "" {
					return fmt.Errorf("unknown service: %s", parts[0])
				}
				val := parts[1]
				if val == "" && i+1 < len(args) {
					val = args[i+1]
					i++
				}
				config.Set(&cfg, svc, val)
				changed = true
				i++
				continue
			}
			if i+1 < len(args) {
				svc := config.NormalizeService(arg)
				if svc == "" {
					return fmt.Errorf("unknown service: %s", arg)
				}
				config.Set(&cfg, svc, args[i+1])
				changed = true
				i += 2
				continue
			}
			// single service name -> prompt
			svc := config.NormalizeService(arg)
			if svc == "" {
				return fmt.Errorf("unknown service: %s", arg)
			}
			val := promptValue(config.Label(svc))
			if val == "" {
				return fmt.Errorf("value required for %s", svc)
			}
			config.Set(&cfg, svc, val)
			changed = true
			i++
		}

		if !changed {
			// Interactive form (works with piped input too)
			fmt.Println("Fill in environment values (press Enter to keep current):")
			reader := bufio.NewReader(os.Stdin)
			for _, svc := range config.Services() {
				current := config.Get(cfg, svc)
				if current == "" {
					current = "(not set)"
				}
				fmt.Printf("%s [%s]: ", config.Label(svc), current)
				line, _ := reader.ReadString('\n')
				val := strings.TrimSpace(line)
				if val != "" {
					config.Set(&cfg, svc, val)
					changed = true
				}
			}
			if !changed {
				return fmt.Errorf("no values entered")
			}
		}

		if err := config.Save(cfg, path); err != nil {
			return err
		}
		printAll(cfg)
		return nil
	},
}

func promptValue(label string) string {
	fmt.Printf("%s value: ", label)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func init() {
	setCmd.Flags().StringVarP(&setNeonFlag, "neon", "n", "", "Neon environment value")
	setCmd.Flags().StringVarP(&setFirebaseFlag, "firebase", "f", "", "Firebase environment value")
	setCmd.Flags().StringVarP(&setGeminiFlag, "gemini", "g", "", "Gemini environment value")
	rootCmd.AddCommand(setCmd)
}