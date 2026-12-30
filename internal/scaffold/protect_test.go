package scaffold

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gospecify/gospecify/internal/domain"
)

const (
	planSkillRel = ".cursor/skills/gospecify-plan/SKILL.md"
	ruleRel      = ".cursor/rules/gospecify.mdc"
)

func initProject(t *testing.T, integrationKey string) string {
	t.Helper()
	root := t.TempDir()
	if err := RunInit(domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, integrationKey),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "en",
	}); err != nil {
		t.Fatal(err)
	}
	return root
}

// upgradeToPT upgrades an English project to Portuguese, so every managed file has new content.
func upgradeToPT(t *testing.T, root string, dryRun, force bool) UpgradeSkillsResult {
	t.Helper()
	result, err := RunUpgradeSkills(domain.UpgradeSkillsOptions{
		ProjectRoot: root,
		ProjectName: "demo",
		Integration: mustIntegration(t, "cursor-agent"),
		Locale:      "pt",
		DryRun:      dryRun,
		Force:       force,
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUpgradeSkipsEditedFile(t *testing.T) {
	root := initProject(t, "cursor-agent")
	path := filepath.Join(root, planSkillRel)
	edited := mustRead(t, path) + "\nteam customization\n"
	mustWrite(t, path, edited)

	// The second run guards against recording the edited hash, which would drop the protection.
	for run := 1; run <= 2; run++ {
		result := upgradeToPT(t, root, false, false)
		if !slices.Equal(result.Skipped, []string{planSkillRel}) {
			t.Fatalf("run %d: skipped=%v", run, result.Skipped)
		}
		if slices.Contains(result.Paths, planSkillRel) {
			t.Fatalf("run %d: edited file listed as updated", run)
		}
		if mustRead(t, path) != edited {
			t.Fatalf("run %d: edited file was overwritten", run)
		}
	}
	other := mustRead(t, filepath.Join(root, ".cursor/skills/gospecify-specify/SKILL.md"))
	if !strings.Contains(other, "## Passos") {
		t.Fatal("unedited skill must still be upgraded")
	}
}

func TestUpgradeForceOverwritesEditedFile(t *testing.T) {
	root := initProject(t, "cursor-agent")
	path := filepath.Join(root, planSkillRel)
	mustWrite(t, path, "edited\n")

	result := upgradeToPT(t, root, false, true)
	if len(result.Skipped) != 0 || !slices.Contains(result.Paths, planSkillRel) {
		t.Fatalf("paths=%v skipped=%v", result.Paths, result.Skipped)
	}
	if mustRead(t, path) != SkillContent("plan", "demo", "pt") {
		t.Fatal("force must restore generated content")
	}
}

func TestUpgradeDryRunReportsSkippedWithoutWriting(t *testing.T) {
	root := initProject(t, "cursor-agent")
	mustWrite(t, filepath.Join(root, planSkillRel), "edited\n")
	manifestPath := filepath.Join(root, ".specify", "managed.json")
	before := mustRead(t, manifestPath)

	result := upgradeToPT(t, root, true, false)
	if !slices.Equal(result.Skipped, []string{planSkillRel}) {
		t.Fatalf("skipped=%v", result.Skipped)
	}
	if mustRead(t, manifestPath) != before {
		t.Fatal("dry-run must not change managed.json")
	}
}

func TestUpgradeSkipsUntrackedFile(t *testing.T) {
	root := initProject(t, "cursor-agent")
	mustWrite(t, filepath.Join(root, ".specify", "managed.json"), `{"files":{}}`)

	result := upgradeToPT(t, root, false, false)
	if len(result.Paths) != 0 || len(result.Skipped) != len(domain.SkillNames())+2 {
		t.Fatalf("paths=%v skipped=%v", result.Paths, result.Skipped)
	}
}

func TestUpgradeInvalidManifestWritesNothing(t *testing.T) {
	root := initProject(t, "cursor-agent")
	mustWrite(t, filepath.Join(root, ".specify", "managed.json"), "{")
	path := filepath.Join(root, planSkillRel)
	before := mustRead(t, path)

	if _, err := RunUpgradeSkills(domain.UpgradeSkillsOptions{
		ProjectRoot: root,
		Integration: mustIntegration(t, "cursor-agent"),
		Locale:      "pt",
		Force:       true,
	}); err == nil {
		t.Fatal("expected error for invalid managed.json")
	}
	if mustRead(t, path) != before {
		t.Fatal("nothing must be written when managed.json is invalid")
	}
}

func TestUpgradeTreatsCRLFAsUnedited(t *testing.T) {
	root := initProject(t, "cursor-agent")
	path := filepath.Join(root, planSkillRel)
	mustWrite(t, path, strings.ReplaceAll(mustRead(t, path), "\n", "\r\n"))

	if result := upgradeToPT(t, root, false, false); len(result.Skipped) != 0 {
		t.Fatalf("CRLF checkout must not count as an edit: %v", result.Skipped)
	}
}

func TestUpgradeIsIdempotent(t *testing.T) {
	root := initProject(t, "cursor-agent")
	upgradeToPT(t, root, false, false)
	result := upgradeToPT(t, root, false, false)
	if len(result.Paths) != 0 || len(result.Skipped) != 0 {
		t.Fatalf("paths=%v skipped=%v", result.Paths, result.Skipped)
	}
}

func TestRuleOnlyForCursor(t *testing.T) {
	root := initProject(t, "cursor-agent")
	rule := mustRead(t, filepath.Join(root, ruleRel))
	if !strings.HasPrefix(rule, "---\n") || !strings.Contains(rule, "\nalwaysApply: true\n") {
		t.Fatalf("expected always-applied rule:\n%s", rule)
	}
	if !strings.Contains(rule, ".specify/constitution.md") {
		t.Fatalf("rule must point to the constitution:\n%s", rule)
	}

	for _, key := range []string{"copilot", "claude", "generic"} {
		other := initProject(t, key)
		if _, err := os.Stat(filepath.Join(other, ".cursor")); !os.IsNotExist(err) {
			t.Fatalf("%s must not create .cursor: %v", key, err)
		}
	}
}

func TestUpgradeAddsRuleToExistingProject(t *testing.T) {
	root := initProject(t, "cursor-agent")
	if err := os.Remove(filepath.Join(root, ruleRel)); err != nil {
		t.Fatal(err)
	}
	if result := upgradeToPT(t, root, false, false); !slices.Contains(result.Paths, ruleRel) {
		t.Fatalf("expected rule in paths: %v", result.Paths)
	}
	if mustRead(t, filepath.Join(root, ruleRel)) != RuleContent("demo", "pt") {
		t.Fatal("unexpected rule content")
	}
}

func TestSkillsCarryGateAndTraceability(t *testing.T) {
	tests := []struct{ locale, step, want string }{
		{"en", "specify", "CA-01"},
		{"en", "plan", "Test strategy"},
		{"en", "tasks", "fails before the fix"},
		{"en", "implement", "only after the suite passes"},
		{"en", "converge", "CONVERGENCE.md: for each"},
		{"pt", "specify", "CA-01"},
		{"pt", "plan", "Estratégia de testes"},
		{"pt", "tasks", "falha antes e passa depois"},
		{"pt", "implement", "só depois da suíte verde"},
		{"pt", "converge", "CONVERGENCE.md: para cada"},
		{"es", "specify", "CA-01"},
		{"es", "plan", "Estrategia de pruebas"},
		{"es", "tasks", "falle antes y pase después"},
		{"es", "implement", "solo cuando la suite pase"},
		{"es", "converge", "CONVERGENCE.md: para cada"},
	}
	for _, tt := range tests {
		if out := SkillContent(tt.step, "demo", tt.locale); !strings.Contains(out, tt.want) {
			t.Errorf("%s/%s: missing %q", tt.locale, tt.step, tt.want)
		}
	}
}

func TestTasksTemplateIsNotThePlan(t *testing.T) {
	for locale, title := range map[string]string{"en": "# Tasks", "pt": "# Tarefas", "es": "# Tareas"} {
		out, err := RenderTemplate("tasks.md.tmpl", locale, TemplateData{FeatureSlug: "feature-x"})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(out, title) || !strings.Contains(out, "- [ ] T1") {
			t.Errorf("%s: unexpected tasks template:\n%s", locale, out)
		}
	}
}
