package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gospecify/gospecify/internal/domain"
)

func TestInitCursorSkillRichContent(t *testing.T) {
	root := t.TempDir()
	if err := RunInit(domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "cursor-agent"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "en",
	}); err != nil {
		t.Fatal(err)
	}

	skillPath := filepath.Join(root, ".cursor", "skills", "gospecify-specify", "SKILL.md")
	text := mustRead(t, skillPath)
	if !strings.HasPrefix(text, "---\n") {
		t.Fatalf("expected frontmatter: %s", text)
	}
	if !strings.Contains(text, "name: gospecify-specify\n") {
		t.Fatalf("expected name: %s", text)
	}
	if !strings.Contains(text, "## Steps") || !strings.Contains(text, "## Warnings") || !strings.Contains(text, "## SDD flow") {
		t.Fatalf("expected rich skill content on init: %s", text)
	}
}

func TestInitAndUpgradeGenericRichContent(t *testing.T) {
	root := t.TempDir()
	if err := RunInit(domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "generic"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "es",
	}); err != nil {
		t.Fatal(err)
	}

	cmdPath := filepath.Join(root, ".specify", "commands", "gospecify-implement.md")
	initText := mustRead(t, cmdPath)
	if strings.HasPrefix(initText, "---") {
		t.Fatal("generic init must not write frontmatter")
	}
	if !strings.Contains(initText, "## Pasos") || !strings.Contains(initText, "## Avisos") {
		t.Fatalf("expected rich Spanish command on init: %s", initText)
	}

	if err := os.WriteFile(cmdPath, []byte("# stale\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunUpgradeSkills(domain.UpgradeSkillsOptions{
		ProjectRoot: root,
		ProjectName: "demo",
		Integration: mustIntegration(t, "generic"),
		Locale:      "es",
		Force:       true,
	}); err != nil {
		t.Fatal(err)
	}
	upgraded := mustRead(t, cmdPath)
	if strings.HasPrefix(upgraded, "---") {
		t.Fatal("generic upgrade must not write frontmatter")
	}
	if !strings.Contains(upgraded, "## Pasos") {
		t.Fatalf("expected rich content after generic upgrade: %s", upgraded)
	}
	if _, err := os.Stat(filepath.Join(root, ".specify", "commands", "gospecify-implement", "SKILL.md")); !os.IsNotExist(err) {
		t.Fatalf("generic must not create SKILL.md: %v", err)
	}
}

func TestUpgradeSkillsPropagatesRichBodyPreservingSDD(t *testing.T) {
	root := t.TempDir()
	if err := RunInit(domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "copilot"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "en",
	}); err != nil {
		t.Fatal(err)
	}

	constitutionPath := filepath.Join(root, ".specify", "constitution.md")
	specPath := filepath.Join(root, ".specify", "specs", domain.DefaultFeatureSlug, "spec.md")
	configPath := filepath.Join(root, ".specify", "config.toml")
	constitutionBefore := mustRead(t, constitutionPath)
	specBefore := mustRead(t, specPath)
	configBefore := mustRead(t, configPath)

	skillPath := filepath.Join(root, ".github", "skills", "gospecify-plan", "SKILL.md")
	if err := os.WriteFile(skillPath, []byte("# old\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := RunUpgradeSkills(domain.UpgradeSkillsOptions{
		ProjectRoot: root,
		ProjectName: "demo",
		Integration: mustIntegration(t, "copilot"),
		Locale:      "pt",
		Force:       true,
	}); err != nil {
		t.Fatal(err)
	}

	skill := mustRead(t, skillPath)
	if !strings.Contains(skill, "## Passos") || !strings.Contains(skill, "## Avisos") {
		t.Fatalf("expected rich upgraded skill: %s", skill)
	}
	if mustRead(t, constitutionPath) != constitutionBefore {
		t.Fatal("constitution must stay intact")
	}
	if mustRead(t, specPath) != specBefore {
		t.Fatal("specs must stay intact")
	}
	if mustRead(t, configPath) != configBefore {
		t.Fatal("config.toml must stay intact")
	}
}
