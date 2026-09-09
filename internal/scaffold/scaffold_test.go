package scaffold

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gospecify/gospecify/internal/domain"
)

func TestRenderSpecTemplate(t *testing.T) {
	out, err := RenderTemplate("spec.md.tmpl", "en", TemplateData{
		ProjectName: "demo-app",
		FeatureSlug: "feature-inicial",
		Date:        "2026-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "demo-app") {
		t.Fatalf("expected project name in output: %s", out)
	}
	if !strings.Contains(out, "feature-inicial") {
		t.Fatalf("expected feature slug in output: %s", out)
	}
	if !strings.Contains(out, "User stories") {
		t.Fatalf("expected English section in output: %s", out)
	}
}

func TestRenderSpecTemplatePortuguese(t *testing.T) {
	out, err := RenderTemplate("spec.md.tmpl", "pt", TemplateData{
		ProjectName: "demo-app",
		FeatureSlug: "feature-inicial",
		Date:        "2026-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Histórias de usuário") {
		t.Fatalf("expected Portuguese section in output: %s", out)
	}
	if !strings.Contains(out, "Problema") {
		t.Fatalf("expected Portuguese problem section in output: %s", out)
	}
}

func TestRenderSpecTemplateUnknownLocaleFallback(t *testing.T) {
	out, err := RenderTemplate("spec.md.tmpl", "fr", TemplateData{
		ProjectName: "demo-app",
		FeatureSlug: "feature-inicial",
		Date:        "2026-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "User stories") {
		t.Fatalf("expected English fallback for unknown locale: %s", out)
	}
}

func TestSkillContentFrontmatter(t *testing.T) {
	out := SkillContent("specify", "demo-app", "en")
	if !strings.HasPrefix(out, "---\n") {
		t.Fatalf("expected YAML frontmatter at start: %s", out)
	}
	if !strings.Contains(out, "name: gospecify-specify\n") {
		t.Fatalf("expected skill name in frontmatter: %s", out)
	}
	if !strings.Contains(out, "description: ") {
		t.Fatalf("expected description in frontmatter: %s", out)
	}
	if !strings.Contains(out, "## Instruction") {
		t.Fatalf("expected markdown body after frontmatter: %s", out)
	}
	if !strings.Contains(out, "demo-app") {
		t.Fatalf("expected project name in body: %s", out)
	}
	if !strings.Contains(out, ".specify/specs/<feature>/spec.md") {
		t.Fatalf("expected SDD artifact paths in body: %s", out)
	}
}

func TestSkillContentAllStepsHaveNameAndDescription(t *testing.T) {
	for _, step := range domain.SkillNames() {
		out := SkillContent(step, "demo-app", "en")
		wantName := "name: " + NormalizeSkillDirName(step) + "\n"
		if !strings.Contains(out, wantName) {
			t.Fatalf("step %s: missing %q in:\n%s", step, wantName, out)
		}
		if !strings.Contains(out, "description: ") {
			t.Fatalf("step %s: missing description in:\n%s", step, out)
		}
	}
}

func TestSkillContentNameStable(t *testing.T) {
	out := SkillContent("specify", "demo-app", "en")
	if !strings.Contains(out, "name: gospecify-specify\n") {
		t.Fatalf("expected stable skill name gospecify-specify: %s", out)
	}
	outPrefixed := SkillContent("gospecify-specify", "demo-app", "en")
	if !strings.Contains(outPrefixed, "name: gospecify-specify\n") {
		t.Fatalf("expected NormalizeSkillDirName to keep stable id: %s", outPrefixed)
	}
}

func TestSkillContentDescriptionByLocale(t *testing.T) {
	en := SkillContent("specify", "demo-app", "en")
	pt := SkillContent("specify", "demo-app", "pt")
	es := SkillContent("specify", "demo-app", "es")

	_, enBody := lookupSkillBody("en", "specify")
	_, ptBody := lookupSkillBody("pt", "specify")
	_, esBody := lookupSkillBody("es", "specify")
	enDesc := strconv.Quote(enBody.Summary)
	ptDesc := strconv.Quote(ptBody.Summary)
	esDesc := strconv.Quote(esBody.Summary)

	if !strings.Contains(en, "description: "+enDesc) {
		t.Fatalf("expected English description %s in:\n%s", enDesc, en)
	}
	if !strings.Contains(pt, "description: "+ptDesc) {
		t.Fatalf("expected Portuguese description %s in:\n%s", ptDesc, pt)
	}
	if !strings.Contains(es, "description: "+esDesc) {
		t.Fatalf("expected Spanish description %s in:\n%s", esDesc, es)
	}
	if enDesc == ptDesc || ptDesc == esDesc {
		t.Fatal("expected descriptions to differ across locales")
	}
}

func TestSkillContentUnknownLocaleFallback(t *testing.T) {
	out := SkillContent("specify", "demo-app", "fr")
	_, enBody := lookupSkillBody("en", "specify")
	enDesc := strconv.Quote(enBody.Summary)
	if !strings.Contains(out, "description: "+enDesc) {
		t.Fatalf("expected English fallback description: %s", out)
	}
	if !strings.Contains(out, "## Instruction") {
		t.Fatalf("expected English section headers on fallback: %s", out)
	}
	if !strings.Contains(out, "## Steps") || !strings.Contains(out, "## Warnings") {
		t.Fatalf("expected rich English body on locale fallback: %s", out)
	}
}

func TestSkillContentPortuguese(t *testing.T) {
	out := SkillContent("specify", "demo-app", "pt")
	if !strings.Contains(out, "Instrução") {
		t.Fatalf("expected Portuguese instruction header: %s", out)
	}
	if !strings.Contains(out, "Defina o que construir") {
		t.Fatalf("expected Portuguese skill description: %s", out)
	}
	if !strings.Contains(out, "## Passos") {
		t.Fatalf("expected Portuguese steps section: %s", out)
	}
	if !strings.Contains(out, "## Avisos") {
		t.Fatalf("expected Portuguese warnings section: %s", out)
	}
	if !strings.Contains(out, "**specify**") {
		t.Fatalf("expected current phase highlighted in SDD flow: %s", out)
	}
}

func TestSkillContentRichSectionsAllSteps(t *testing.T) {
	for _, step := range domain.SkillNames() {
		out := SkillContent(step, "demo-app", "en")
		if !strings.Contains(out, "## Steps") {
			t.Fatalf("step %s: missing Steps section:\n%s", step, out)
		}
		if !strings.Contains(out, "## Warnings") {
			t.Fatalf("step %s: missing Warnings section:\n%s", step, out)
		}
		if !strings.Contains(out, "## SDD flow") {
			t.Fatalf("step %s: missing SDD flow section:\n%s", step, out)
		}
		if !strings.Contains(out, "**"+step+"**") {
			t.Fatalf("step %s: expected highlighted phase in flow:\n%s", step, out)
		}
	}
}

func TestCommandContentNoFrontmatter(t *testing.T) {
	out := CommandContent("specify", "demo-app", "en")
	if strings.HasPrefix(out, "---") {
		t.Fatalf("generic commands must not have YAML frontmatter: %s", out)
	}
	if !strings.Contains(out, "# gospecify-specify") {
		t.Fatalf("expected command markdown body: %s", out)
	}
}

func TestInitGenericNoSkillMarkdown(t *testing.T) {
	root := t.TempDir()
	opts := domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "generic"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "en",
	}
	if err := RunInit(opts); err != nil {
		t.Fatal(err)
	}

	cmdPath := filepath.Join(root, ".specify", "commands", "gospecify-specify.md")
	data, err := os.ReadFile(cmdPath)
	if err != nil {
		t.Fatalf("expected generic command file: %v", err)
	}
	if strings.HasPrefix(string(data), "---") {
		t.Fatalf("generic command must not have frontmatter: %s", data)
	}
	text := string(data)
	if !strings.Contains(text, "## Steps") || !strings.Contains(text, "## Warnings") {
		t.Fatalf("expected rich generic command on init: %s", text)
	}

	skillPath := filepath.Join(root, ".specify", "commands", "gospecify-specify", "SKILL.md")
	if _, err := os.Stat(skillPath); !os.IsNotExist(err) {
		t.Fatalf("generic must not create SKILL.md, got err=%v", err)
	}
	for _, rootSkills := range []string{".cursor/skills", ".github/skills", ".claude/skills"} {
		if _, err := os.Stat(filepath.Join(root, rootSkills)); !os.IsNotExist(err) {
			t.Fatalf("generic must not create %s", rootSkills)
		}
	}
}

func TestInitCursorSkillHasFrontmatter(t *testing.T) {
	root := t.TempDir()
	opts := domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "cursor-agent"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "pt",
	}
	if err := RunInit(opts); err != nil {
		t.Fatal(err)
	}

	skillPath := filepath.Join(root, ".cursor", "skills", "gospecify-specify", "SKILL.md")
	data, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "---\n") {
		t.Fatalf("expected frontmatter: %s", text)
	}
	if !strings.Contains(text, "name: gospecify-specify\n") {
		t.Fatalf("expected name in skill file: %s", text)
	}
	ptDesc := strconv.Quote(func() string {
		_, body := lookupSkillBody("pt", "specify")
		return body.Summary
	}())
	if !strings.Contains(text, "description: "+ptDesc) {
		t.Fatalf("expected Portuguese description in skill file: %s", text)
	}
	if !strings.Contains(text, "## Passos") {
		t.Fatalf("expected rich steps section in skill file: %s", text)
	}
}
