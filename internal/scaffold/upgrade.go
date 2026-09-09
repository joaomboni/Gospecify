package scaffold

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gospecify/gospecify/internal/domain"
)

// UpgradeSkillsResult describes paths touched (or that would be touched) by an upgrade.
type UpgradeSkillsResult struct {
	Paths  []string
	DryRun bool
}

// IntegrationSkillRelPath returns the slash-separated relative path for a managed skill/command file.
func IntegrationSkillRelPath(integration domain.Integration, step string) string {
	name := NormalizeSkillDirName(step)
	switch integration.Layout {
	case domain.LayoutCommands:
		return filepath.ToSlash(filepath.Join(integration.SkillsRoot, name+".md"))
	default:
		return filepath.ToSlash(filepath.Join(integration.SkillsRoot, name, "SKILL.md"))
	}
}

// IntegrationSkillAbsPath joins project root with IntegrationSkillRelPath.
func IntegrationSkillAbsPath(projectRoot string, integration domain.Integration, step string) string {
	return filepath.Join(projectRoot, filepath.FromSlash(IntegrationSkillRelPath(integration, step)))
}

// IntegrationSkillContent returns rendered content for a managed skill/command step.
func IntegrationSkillContent(integration domain.Integration, step, projectName, locale string) string {
	if integration.Layout == domain.LayoutCommands {
		return CommandContent(step, projectName, locale)
	}
	return SkillContent(step, projectName, locale)
}

// RunUpgradeSkills regenerates managed skill/command files for an existing project.
// It never writes constitution.md, config.toml, or files under .specify/specs/.
func RunUpgradeSkills(opts domain.UpgradeSkillsOptions) (UpgradeSkillsResult, error) {
	result := UpgradeSkillsResult{DryRun: opts.DryRun}

	specifyDir := filepath.Join(opts.ProjectRoot, ".specify")
	if st, err := os.Stat(specifyDir); err != nil || !st.IsDir() {
		return result, fmt.Errorf(".specify not found in %s", opts.ProjectRoot)
	}

	projectName := opts.ProjectName
	if projectName == "" {
		projectName = filepath.Base(opts.ProjectRoot)
	}

	relPaths := make([]string, 0, len(domain.SkillNames()))
	for _, step := range domain.SkillNames() {
		relPaths = append(relPaths, IntegrationSkillRelPath(opts.Integration, step))
	}
	result.Paths = relPaths

	if opts.DryRun {
		return result, nil
	}

	for _, step := range domain.SkillNames() {
		content := IntegrationSkillContent(opts.Integration, step, projectName, opts.Locale)
		dest := IntegrationSkillAbsPath(opts.ProjectRoot, opts.Integration, step)
		if err := writeFile(dest, content); err != nil {
			return result, err
		}
	}

	if err := updateManagedManifest(opts.ProjectRoot, relPaths); err != nil {
		return result, err
	}
	return result, nil
}
