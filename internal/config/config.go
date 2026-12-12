package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Neon     string `json:"neon"`
	Firebase string `json:"firebase"`
	Gemini   string `json:"gemini"`
	Discord  string `json:"discord"`
}

var loadedPath string

func defaultPath() string {
	if p := os.Getenv("NINO_CLI_CONFIG"); p != "" {
		return p
	}
	return ".nino-cli.json"
}

func homePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".nino-cli", "config.json")
}

// Load reads the config from the first existing candidate location.
func Load() (Config, string, error) {
	var cfg Config
	candidates := []string{}
	if p := os.Getenv("NINO_CLI_CONFIG"); p != "" {
		candidates = append(candidates, p)
	}
	candidates = append(candidates, ".nino-cli.json")
	if hp := homePath(); hp != "" {
		candidates = append(candidates, hp)
	}

	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, p, fmt.Errorf("invalid config %s: %w", p, err)
		}
		loadedPath = p
		applyEnvFallback(&cfg)
		return cfg, p, nil
	}

	path := defaultPath()
	if path == "" {
		path = ".nino-cli.json"
	}
	loadedPath = path
	applyEnvFallback(&cfg)
	return cfg, path, nil
}

// applyEnvFallback fills config values from environment variables and .env file.
// .env (and env vars) take precedence over stored config so all keys are read
// from .env as the single source of truth.
func applyEnvFallback(cfg *Config) {
	if v := os.Getenv("NEON_DATABASE_URL"); v != "" {
		cfg.Neon = v
	} else if v := os.Getenv("DATABASE_URL"); v != "" {
		cfg.Neon = v
	} else if v := envFileValue("NEON_DATABASE_URL"); v != "" {
		cfg.Neon = v
	} else if v := envFileValue("DATABASE_URL"); v != "" {
		cfg.Neon = v
	}
	if v := os.Getenv("FIREBASE_CONFIG"); v != "" {
		cfg.Firebase = v
	} else if v := envFileValue("FIREBASE_CONFIG"); v != "" {
		cfg.Firebase = v
	}
	if v := os.Getenv("GEMINI_API_KEY"); v != "" {
		cfg.Gemini = v
	} else if v := envFileValue("GEMINI_API_KEY"); v != "" {
		cfg.Gemini = v
	}
	if v := os.Getenv("DISCORD_WEBHOOK_URL"); v != "" {
		cfg.Discord = v
	} else if v := envFileValue("DISCORD_WEBHOOK_URL"); v != "" {
		cfg.Discord = v
	}
}

// EnvFileValue reads a value from .env files (exported for reuse).
func EnvFileValue(key string) string {
	return envFileValue(key)
}

func envFileValue(key string) string {
	paths := []string{".env"}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".nino-cli", ".env"), filepath.Join(home, ".env"))
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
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
	}
	return ""
}
// Save writes the config to the given path (or the last loaded path).
func Save(cfg Config, path string) error {
	if path == "" {
		if loadedPath != "" {
			path = loadedPath
		} else {
			path = defaultPath()
		}
	}
	loadedPath = path

	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return err
	}

	// Keep a standard .env file in sync when possible.
	syncEnvFile(cfg)
	return nil
}

func syncEnvFile(cfg Config) {
	path := ".env"
	var lines []string

	data, err := os.ReadFile(path)
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			lines = append(lines, line)
		}
	}

	set := func(key, val string) {
		if val == "" {
			return
		}
		found := false
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, key+"=") {
				lines[i] = key + "=" + val
				found = true
			}
		}
		if !found {
			lines = append(lines, key+"="+val)
		}
	}

	set("NEON_DATABASE_URL", cfg.Neon)
	set("FIREBASE_CONFIG", cfg.Firebase)
	set("GEMINI_API_KEY", cfg.Gemini)
	set("DISCORD_WEBHOOK_URL", cfg.Discord)

	out := strings.Join(lines, "\n")
	if !strings.HasSuffix(out, "\n") && len(lines) > 0 {
		out += "\n"
	}
	_ = os.WriteFile(path, []byte(out), 0644)
}

func NormalizeService(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "neon", "neon_database_url", "neon-db", "neondb":
		return "neon"
	case "firebase", "firebase_config", "firebase-config":
		return "firebase"
	case "gemini", "gemini_api_key", "gemini-api-key", "gemini_key":
		return "gemini"
	case "discord", "discord_webhook", "discord-webhook", "discordwebhook", "discord_webhook_url", "webhook":
		return "discord"
	}
	return ""
}

func Set(cfg *Config, service, value string) {
	switch NormalizeService(service) {
	case "neon":
		cfg.Neon = value
	case "firebase":
		cfg.Firebase = value
	case "gemini":
		cfg.Gemini = value
	case "discord":
		cfg.Discord = value
	}
}

func Get(cfg Config, service string) string {
	switch NormalizeService(service) {
	case "neon":
		return cfg.Neon
	case "firebase":
		return cfg.Firebase
	case "gemini":
		return cfg.Gemini
	case "discord":
		return cfg.Discord
	}
	return ""
}

func Services() []string {
	return []string{"neon", "firebase", "gemini", "discord"}
}

func Label(service string) string {
	switch NormalizeService(service) {
	case "neon":
		return "Neon"
	case "firebase":
		return "Firebase"
	case "gemini":
		return "Gemini"
	case "discord":
		return "Discord Webhook"
	}
	return service
}
