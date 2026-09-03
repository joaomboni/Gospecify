package scaffold

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gospecify/gospecify/internal/domain"
)

// RunCreateFeature scaffolds spec/plan/tasks for a new feature in an existing project.
func RunCreateFeature(opts domain.CreateFeatureOptions) error {
	specifyDir := filepath.Join(opts.ProjectRoot, ".specify")
	if _, err := os.Stat(specifyDir); err != nil {
		return fmt.Errorf(".specify not found in %s", opts.ProjectRoot)
	}

	cfg, err := domain.LoadProjectConfig(opts.ProjectRoot)
	if err != nil {
		return err
	}

	featureDir := filepath.Join(specifyDir, "specs", opts.FeatureSlug)
	if st, err := os.Stat(featureDir); err == nil && st.IsDir() && !opts.Force {
		return fmt.Errorf("%s already exists; use --force to overwrite managed files", featureDir)
	}

	data := NewTemplateData(cfg.ProjectName, opts.FeatureSlug, cfg.DefaultIntegration)
	if err := writeFeatureArtifacts(opts.ProjectRoot, data, opts.FeatureSlug, opts.Locale); err != nil {
		return err
	}

	relPaths := []string{
		filepath.ToSlash(filepath.Join(".specify", "specs", opts.FeatureSlug, "spec.md")),
		filepath.ToSlash(filepath.Join(".specify", "specs", opts.FeatureSlug, "plan.md")),
		filepath.ToSlash(filepath.Join(".specify", "specs", opts.FeatureSlug, "tasks.md")),
	}
	return updateManagedManifest(opts.ProjectRoot, relPaths)
}

func writeFeatureArtifacts(root string, data TemplateData, featureSlug, locale string) error {
	featureDir := filepath.Join(root, ".specify", "specs", featureSlug)
	files := map[string]string{
		"spec.md.tmpl":  filepath.Join(featureDir, "spec.md"),
		"plan.md.tmpl":  filepath.Join(featureDir, "plan.md"),
		"tasks.md.tmpl": filepath.Join(featureDir, "tasks.md"),
	}
	for tmpl, dest := range files {
		content, err := RenderTemplate(tmpl, locale, data)
		if err != nil {
			return err
		}
		if err := writeFile(dest, content); err != nil {
			return err
		}
	}
	return nil
}

func updateManagedManifest(projectRoot string, relPaths []string) error {
	manifestPath := filepath.Join(projectRoot, ".specify", "managed.json")
	var manifest managedManifest
	if data, err := os.ReadFile(manifestPath); err == nil {
		if err := json.Unmarshal(data, &manifest); err != nil {
			return fmt.Errorf("parse managed.json: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read managed.json: %w", err)
	}
	if manifest.Files == nil {
		manifest.Files = map[string]string{}
	}
	for _, rel := range relPaths {
		abs := filepath.Join(projectRoot, filepath.FromSlash(rel))
		sum, err := fileHash(abs)
		if err != nil {
			return fmt.Errorf("hash %s: %w", rel, err)
		}
		manifest.Files[rel] = sum
	}
	return writeManagedManifest(filepath.Join(projectRoot, ".specify"), manifest)
}
