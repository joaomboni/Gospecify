package domain

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

const FeaturePrefix = "feature-"

// CreateFeatureOptions captures validated create-feat parameters.
type CreateFeatureOptions struct {
	ProjectRoot string
	FeatureSlug string
	Locale      string
	Force       bool
}

// UpgradeSkillsOptions captures validated upgrade-skills parameters.
type UpgradeSkillsOptions struct {
	ProjectRoot string
	ProjectName string
	Integration Integration
	Locale      string
	DryRun      bool
	// Force overwrites managed files even when they were edited.
	Force bool
}

// ProjectConfig holds fields read from .specify/config.toml.
type ProjectConfig struct {
	ProjectName        string `toml:"project_name"`
	DefaultIntegration string `toml:"default_integration"`
}

// FindProjectRoot walks up from start until a .specify directory is found.
func FindProjectRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}
	for {
		specifyDir := filepath.Join(dir, ".specify")
		if st, err := os.Stat(specifyDir); err == nil && st.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("not a gospecify project: .specify not found")
		}
		dir = parent
	}
}

// LoadProjectConfig reads project metadata from .specify/config.toml.
func LoadProjectConfig(projectRoot string) (ProjectConfig, error) {
	path := filepath.Join(projectRoot, ".specify", "config.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		return ProjectConfig{}, fmt.Errorf("read config.toml: %w", err)
	}
	var cfg ProjectConfig
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return ProjectConfig{}, fmt.Errorf("parse config.toml: %w", err)
	}
	if cfg.ProjectName == "" {
		cfg.ProjectName = filepath.Base(projectRoot)
	}
	return cfg, nil
}

// BuildFeatureSlug normalizes user input into feature-<slug>.
func BuildFeatureSlug(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("feature name cannot be empty")
	}
	name = strings.TrimPrefix(name, FeaturePrefix)
	base := slugifyPart(name)
	if base == "" {
		return "", fmt.Errorf("feature name cannot be empty")
	}
	slug := FeaturePrefix + base
	if err := ValidateSlug(slug); err != nil {
		return "", fmt.Errorf("invalid feature name: %w", err)
	}
	return slug, nil
}

func slugifyPart(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	prevHyphen := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevHyphen = false
		case r == ' ', r == '_', r == '-':
			if b.Len() > 0 && !prevHyphen {
				b.WriteRune('-')
				prevHyphen = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
