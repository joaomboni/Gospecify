package scaffold

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gospecify/gospecify/internal/domain"
)

func TestIntegrationSkillRelPath(t *testing.T) {
	cursor := mustIntegration(t, "cursor-agent")
	got := IntegrationSkillRelPath(cursor, "specify")
	want := ".cursor/skills/gospecify-specify/SKILL.md"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	generic := mustIntegration(t, "generic")
	got = IntegrationSkillRelPath(generic, "specify")
	want = ".specify/commands/gospecify-specify.md"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestRunUpgradeSkillsCursorPreservesSDD(t *testing.T) {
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

	constitutionPath := filepath.Join(root, ".specify", "constitution.md")
	specPath := filepath.Join(root, ".specify", "specs", domain.DefaultFeatureSlug, "spec.md")
	constitutionBefore := mustRead(t, constitutionPath)
	specBefore := mustRead(t, specPath)

	skillPath := filepath.Join(root, ".cursor", "skills", "gospecify-specify", "SKILL.md")
	if err := os.WriteFile(skillPath, []byte("# old skill without frontmatter\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := RunUpgradeSkills(domain.UpgradeSkillsOptions{
		ProjectRoot: root,
		ProjectName: "demo",
		Integration: mustIntegration(t, "cursor-agent"),
		Locale:      "pt",
		DryRun:      false,
		Force:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.DryRun {
		t.Fatal("expected DryRun=false")
	}
	// Every skill plus the Cursor rule and guard script; hooks.json does not depend on the locale.
	if want := len(domain.SkillNames()) + 2; len(result.Paths) != want {
		t.Fatalf("expected %d paths, got %d", want, len(result.Paths))
	}

	skill := mustRead(t, skillPath)
	if !strings.HasPrefix(skill, "---\n") {
		t.Fatalf("expected frontmatter after upgrade: %s", skill)
	}
	if !strings.Contains(skill, "name: gospecify-specify\n") {
		t.Fatalf("expected skill name: %s", skill)
	}
	if !strings.Contains(skill, "Instrução") {
		t.Fatalf("expected Portuguese body: %s", skill)
	}
	if !strings.Contains(skill, "## Passos") || !strings.Contains(skill, "## Avisos") {
		t.Fatalf("expected rich content after upgrade: %s", skill)
	}
	if !strings.Contains(skill, "**specify**") {
		t.Fatalf("expected SDD flow highlight after upgrade: %s", skill)
	}

	if mustRead(t, constitutionPath) != constitutionBefore {
		t.Fatal("constitution.md must not change")
	}
	if mustRead(t, specPath) != specBefore {
		t.Fatal("specs must not change")
	}
}

func TestRunUpgradeSkillsGeneric(t *testing.T) {
	root := t.TempDir()
	if err := RunInit(domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "generic"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "en",
	}); err != nil {
		t.Fatal(err)
	}

	cmdPath := filepath.Join(root, ".specify", "commands", "gospecify-specify.md")
	if err := os.WriteFile(cmdPath, []byte("# stale\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := RunUpgradeSkills(domain.UpgradeSkillsOptions{
		ProjectRoot: root,
		ProjectName: "demo",
		Integration: mustIntegration(t, "generic"),
		Locale:      "en",
		Force:       true,
	}); err != nil {
		t.Fatal(err)
	}

	text := mustRead(t, cmdPath)
	if strings.HasPrefix(text, "---") {
		t.Fatalf("generic commands must not have frontmatter: %s", text)
	}
	if !strings.Contains(text, "# gospecify-specify") {
		t.Fatalf("expected regenerated command: %s", text)
	}
	if !strings.Contains(text, "## Steps") || !strings.Contains(text, "## Warnings") {
		t.Fatalf("expected rich command body after upgrade: %s", text)
	}
	skillPath := filepath.Join(root, ".specify", "commands", "gospecify-specify", "SKILL.md")
	if _, err := os.Stat(skillPath); !os.IsNotExist(err) {
		t.Fatalf("generic must not create SKILL.md: %v", err)
	}
}

func TestRunUpgradeSkillsDryRun(t *testing.T) {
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
	before := mustRead(t, skillPath)
	beforeHash := sha256Hex(before)

	result, err := RunUpgradeSkills(domain.UpgradeSkillsOptions{
		ProjectRoot: root,
		ProjectName: "demo",
		Integration: mustIntegration(t, "cursor-agent"),
		Locale:      "pt",
		DryRun:      true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.DryRun {
		t.Fatal("expected DryRun=true")
	}
	wantRel := ".cursor/skills/gospecify-specify/SKILL.md"
	found := false
	for _, p := range result.Paths {
		if p == wantRel {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected %q in paths: %v", wantRel, result.Paths)
	}
	after := mustRead(t, skillPath)
	if sha256Hex(after) != beforeHash {
		t.Fatal("dry-run must not modify skill files")
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
