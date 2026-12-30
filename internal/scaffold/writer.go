package scaffold

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/gospecify/gospecify/internal/domain"
	"github.com/gospecify/gospecify/internal/version"
)

type projectConfig struct {
	Version             string   `toml:"version"`
	CreatedAt           string   `toml:"created_at"`
	CLIVersion          string   `toml:"cli_version"`
	DefaultIntegration  string   `toml:"default_integration"`
	ProjectName         string   `toml:"project_name"`
	TemplateVersion     string   `toml:"template_version"`
	Integrations        integrationsBlock `toml:"integrations"`
}

type integrationsBlock struct {
	Installed []string `toml:"installed"`
}

type managedManifest struct {
	Files map[string]string `json:"files"`
}

// RunInit scaffolds a project at opts.TargetDir.
func RunInit(opts domain.InitOptions) error {
	specifyDir := filepath.Join(opts.TargetDir, ".specify")
	if err := checkExistingSpecify(specifyDir, opts.Force); err != nil {
		return err
	}

	if err := os.MkdirAll(opts.TargetDir, 0o755); err != nil {
		return fmt.Errorf("create project directory: %w", err)
	}

	tempRoot, err := os.MkdirTemp("", "gospecify-init-*")
	if err != nil {
		return fmt.Errorf("create temp workspace: %w", err)
	}
	defer func() { _ = os.RemoveAll(tempRoot) }()

	data := NewTemplateData(opts.ProjectName, opts.FeatureSlug, opts.Integration.Key)

	if err := writeSpecifyArtifacts(tempRoot, data, opts); err != nil {
		return err
	}
	if err := writeIntegrationFiles(tempRoot, opts); err != nil {
		return err
	}
	if err := patchGitignore(tempRoot); err != nil {
		return err
	}
	if err := writeManagedManifestForTree(tempRoot); err != nil {
		return err
	}

	// An existing hooks.json belongs to the project, even with --force.
	if opts.Integration.HooksPath != "" {
		rel := filepath.FromSlash(opts.Integration.HooksPath)
		if _, err := os.Stat(filepath.Join(opts.TargetDir, rel)); err == nil {
			if err := os.Remove(filepath.Join(tempRoot, rel)); err != nil {
				return fmt.Errorf("keep existing %s: %w", opts.Integration.HooksPath, err)
			}
		}
	}

	if err := copyTree(tempRoot, opts.TargetDir, opts.Force); err != nil {
		return err
	}

	if opts.Integration.HooksPath != "" {
		return ensureProtectedPaths(opts.TargetDir, opts.Locale)
	}

	return nil
}

func checkExistingSpecify(specifyDir string, force bool) error {
	if _, err := os.Stat(specifyDir); err == nil {
		if !force {
			return fmt.Errorf("%s already exists; use --force to overwrite managed files", specifyDir)
		}
	}
	return nil
}

func writeSpecifyArtifacts(root string, data TemplateData, opts domain.InitOptions) error {
	specifyDir := filepath.Join(root, ".specify")
	featureDir := filepath.Join(specifyDir, "specs", opts.FeatureSlug)

	files := map[string]string{
		"constitution.md.tmpl": filepath.Join(specifyDir, "constitution.md"),
		"spec.md.tmpl":         filepath.Join(featureDir, "spec.md"),
		"plan.md.tmpl":         filepath.Join(featureDir, "plan.md"),
		"tasks.md.tmpl":        filepath.Join(featureDir, "tasks.md"),
	}

	for tmpl, dest := range files {
		content, err := RenderTemplate(tmpl, opts.Locale, data)
		if err != nil {
			return err
		}
		if err := writeFile(dest, content); err != nil {
			return err
		}
	}

	cfg := projectConfig{
		Version:            "1",
		CreatedAt:          data.Date,
		CLIVersion:         version.Version,
		DefaultIntegration: opts.Integration.Key,
		ProjectName:        opts.ProjectName,
		TemplateVersion:    "1",
		Integrations: integrationsBlock{
			Installed: []string{opts.Integration.Key},
		},
	}
	configPath := filepath.Join(specifyDir, "config.toml")
	f, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("create config.toml: %w", err)
	}
	if err := toml.NewEncoder(f).Encode(cfg); err != nil {
		_ = f.Close()
		return fmt.Errorf("encode config.toml: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close config.toml: %w", err)
	}

	return nil
}

func writeManagedManifestForTree(root string) error {
	manifest, err := buildManifest(root)
	if err != nil {
		return err
	}
	return writeManagedManifest(filepath.Join(root, ".specify"), manifest)
}

func writeIntegrationFiles(root string, opts domain.InitOptions) error {
	for _, file := range integrationFiles(opts.Integration, opts.ProjectName, opts.Locale) {
		if err := writeFile(filepath.Join(root, filepath.FromSlash(file.RelPath)), file.Content); err != nil {
			return err
		}
	}
	return nil
}

const localIgnoreEntry = ".specify/local/"

func patchGitignore(root string) error {
	const entry = localIgnoreEntry
	path := filepath.Join(root, ".gitignore")
	existing, _ := os.ReadFile(path)
	content := string(existing)
	if !containsLine(content, entry) {
		if len(content) > 0 && content[len(content)-1] != '\n' {
			content += "\n"
		}
		content += "# GoSpecify local overrides\n" + entry + "\n"
	}
	return writeFile(path, content)
}

func containsLine(content, line string) bool {
	for _, l := range stringsSplitLines(content) {
		if l == line {
			return true
		}
	}
	return false
}

func stringsSplitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func buildManifest(root string) (managedManifest, error) {
	m := managedManifest{Files: map[string]string{}}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if rel == ".specify/managed.json" {
			return nil
		}
		sum, err := fileHash(p)
		if err != nil {
			return err
		}
		m.Files[filepath.ToSlash(rel)] = sum
		return nil
	})
	return m, err
}

func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func writeManagedManifest(specifyDir string, manifest managedManifest) error {
	b, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(specifyDir, "managed.json"), string(b))
}

func copyTree(src, dst string, force bool) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		if rel == ".gitignore" {
			return mergeGitignore(target, path)
		}

		if _, err := os.Stat(target); err == nil && !force {
			return nil
		}
		return copyFile(path, target)
	})
}

func mergeGitignore(dst, src string) error {
	newContent, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	existing, _ := os.ReadFile(dst)
	merged := string(existing)
	for _, line := range stringsSplitLines(string(newContent)) {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !containsLine(merged, line) {
			if len(merged) > 0 && merged[len(merged)-1] != '\n' {
				merged += "\n"
			}
			merged += line + "\n"
		}
	}
	if len(merged) == 0 {
		merged = string(newContent)
	}
	return writeFile(dst, merged)
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
