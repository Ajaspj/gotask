package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	AppDirName      = "gotask"
	DefaultDBFile   = "gotask.db"
	DefaultConfigFn = "config.json"

	EnvConfigPath = "GOTASK_CONFIG"
	EnvDBPath     = "GOTASK_DB_PATH"
	EnvExportDir  = "GOTASK_EXPORT_DIR"
	EnvNoColor    = "GOTASK_NO_COLOR"
)

// Config holds runtime configuration resolved from defaults, config file, and environment.
type Config struct {
	ConfigDir  string `json:"-"`
	ConfigFile string `json:"-"`
	DBPath     string `json:"db_path"`
	ExportDir  string `json:"export_dir"`
	NoColor    bool   `json:"no_color"`
}

// Load resolves configuration with precedence: environment variables > config file > defaults.
// It also ensures the application data directory exists.
func Load(explicitConfigPath string) (*Config, error) {
	baseDir, err := defaultConfigDir()
	if err != nil {
		return nil, fmt.Errorf("resolve user config directory: %w", err)
	}

	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create application data directory %q: %w", baseDir, err)
	}

	cfg := &Config{
		ConfigDir:  baseDir,
		ConfigFile: filepath.Join(baseDir, DefaultConfigFn),
		DBPath:     filepath.Join(baseDir, DefaultDBFile),
		ExportDir:  filepath.Join(baseDir, "exports"),
		NoColor:    false,
	}

	configFile := strings.TrimSpace(explicitConfigPath)
	if configFile == "" {
		configFile = strings.TrimSpace(os.Getenv(EnvConfigPath))
	}
	if configFile != "" {
		cfg.ConfigFile = configFile
		if err := applyConfigFile(cfg, configFile, true); err != nil {
			return nil, err
		}
	} else if err := applyConfigFile(cfg, cfg.ConfigFile, false); err != nil {
		return nil, err
	}

	if err := applyEnvOverrides(cfg); err != nil {
		return nil, err
	}

	if cfg.DBPath == "" {
		return nil, errors.New("database path cannot be empty")
	}

	return cfg, nil
}

// DefaultDBPath returns the default SQLite path inside the OS user config directory.
func DefaultDBPath() (string, error) {
	dir, err := defaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, DefaultDBFile), nil
}

func defaultConfigDir() (string, error) {
	userCfgDir, err := os.UserConfigDir()
	if err != nil {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return "", fmt.Errorf("user config dir: %w (home dir fallback: %v)", err, homeErr)
		}
		return filepath.Join(home, "."+AppDirName), nil
	}
	return filepath.Join(userCfgDir, AppDirName), nil
}

type fileConfig struct {
	DBPath    *string `json:"db_path"`
	ExportDir *string `json:"export_dir"`
	NoColor   *bool   `json:"no_color"`
}

func applyConfigFile(cfg *Config, path string, required bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && !required {
			return nil
		}
		return fmt.Errorf("read config file %q: %w", path, err)
	}

	var parsed fileConfig
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("parse config file %q: %w", path, err)
	}

	if parsed.DBPath != nil && strings.TrimSpace(*parsed.DBPath) != "" {
		cfg.DBPath = expandPath(strings.TrimSpace(*parsed.DBPath))
	}
	if parsed.ExportDir != nil && strings.TrimSpace(*parsed.ExportDir) != "" {
		cfg.ExportDir = expandPath(strings.TrimSpace(*parsed.ExportDir))
	}
	if parsed.NoColor != nil {
		cfg.NoColor = *parsed.NoColor
	}

	return nil
}

func applyEnvOverrides(cfg *Config) error {
	if v := strings.TrimSpace(os.Getenv(EnvDBPath)); v != "" {
		cfg.DBPath = expandPath(v)
	}
	if v := strings.TrimSpace(os.Getenv(EnvExportDir)); v != "" {
		cfg.ExportDir = expandPath(v)
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		cfg.NoColor = true
	}
	if v := strings.TrimSpace(os.Getenv(EnvNoColor)); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("invalid %s value %q: expected boolean (true/false/1/0)", EnvNoColor, v)
		}
		cfg.NoColor = b
	}
	return nil
}

func expandPath(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, path[1:])
		}
	}
	return path
}
