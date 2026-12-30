package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/BurntSushi/toml"
)

// UserConfig holds global CLI preferences.
type UserConfig struct {
	Lang string `toml:"lang"`
}

var (
	mu                sync.Mutex
	configDirOverride string
)

// SetConfigDirForTests redirects config to a temp directory.
func SetConfigDirForTests(dir string) {
	mu.Lock()
	defer mu.Unlock()
	configDirOverride = dir
}

// ResetConfigDirForTests clears the test override.
func ResetConfigDirForTests() {
	mu.Lock()
	defer mu.Unlock()
	configDirOverride = ""
}

// ConfigFilePath returns the path to the user config file.
func ConfigFilePath() (string, error) {
	mu.Lock()
	override := configDirOverride
	mu.Unlock()

	if env := os.Getenv("GOSPECIFY_CONFIG_DIR"); env != "" {
		return filepath.Join(env, "config.toml"), nil
	}

	var base string
	var err error
	if override != "" {
		base = override
	} else {
		base, err = os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("user config dir: %w", err)
		}
		base = filepath.Join(base, "gospecify")
	}
	return filepath.Join(base, "config.toml"), nil
}

// Load reads user config; missing file returns empty config.
func Load() (UserConfig, error) {
	path, err := ConfigFilePath()
	if err != nil {
		return UserConfig{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return UserConfig{}, nil
		}
		return UserConfig{}, fmt.Errorf("read config: %w", err)
	}
	var cfg UserConfig
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return UserConfig{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}

// Save writes user config, creating parent dirs as needed.
func Save(cfg UserConfig) error {
	path, err := ConfigFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := toml.NewEncoder(f).Encode(cfg); err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return nil
}
