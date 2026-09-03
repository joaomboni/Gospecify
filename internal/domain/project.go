package domain

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	DefaultFeatureSlug = "feature-inicial"
	MaxSlugLength      = 64
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// InitOptions captures validated init parameters.
type InitOptions struct {
	ProjectName    string
	TargetDir      string
	Integration    Integration
	Force          bool
	NonInteractive bool
	FeatureSlug    string
	Locale         string
}

// ValidateSlug checks project and feature slug rules.
func ValidateSlug(slug string) error {
	if slug == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if len(slug) > MaxSlugLength {
		return fmt.Errorf("name must be at most %d characters", MaxSlugLength)
	}
	if strings.Contains(slug, "..") || strings.ContainsAny(slug, `/\`) {
		return fmt.Errorf("name must not contain path separators or '..'")
	}
	if !slugPattern.MatchString(slug) {
		return fmt.Errorf("name must match [a-z0-9-] (1-64 chars, no leading/trailing hyphen)")
	}
	return nil
}

// ResolveTargetDir determines the output directory for init.
func ResolveTargetDir(cwd, name string, here bool) (string, string, error) {
	if here {
		if name != "" {
			return "", "", fmt.Errorf("cannot pass NAME with --here")
		}
		projectName := filepath.Base(cwd)
		if projectName == "" || projectName == string(filepath.Separator) || projectName == "." {
			return "", "", fmt.Errorf("cannot infer project name from current directory")
		}
		if err := ValidateSlug(projectName); err != nil {
			return "", "", fmt.Errorf("current directory name is not a valid project slug: %w", err)
		}
		return cwd, projectName, nil
	}

	if name == "" {
		return "", "", fmt.Errorf("project NAME is required unless --here is used")
	}
	if err := ValidateSlug(name); err != nil {
		return "", "", fmt.Errorf("invalid project name: %w", err)
	}
	return filepath.Join(cwd, name), name, nil
}
