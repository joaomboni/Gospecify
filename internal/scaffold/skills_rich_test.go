package scaffold

import (
	"strconv"
	"strings"
	"testing"

	"github.com/gospecify/gospecify/internal/domain"
)

func TestSkillContentPortugueseAllPhasesHaveStepsAndWarnings(t *testing.T) {
	for _, step := range domain.SkillNames() {
		out := SkillContent(step, "demo-app", "pt")
		if !strings.Contains(out, "## Passos") {
			t.Fatalf("step %s: missing Passos:\n%s", step, out)
		}
		if !strings.Contains(out, "## Avisos") {
			t.Fatalf("step %s: missing Avisos:\n%s", step, out)
		}
		if !strings.Contains(out, "1. ") {
			t.Fatalf("step %s: expected numbered steps:\n%s", step, out)
		}
		if !strings.Contains(out, "- ") {
			t.Fatalf("step %s: expected warning bullets:\n%s", step, out)
		}
		_, body := lookupSkillBody("pt", step)
		if len(body.Steps) < 3 {
			t.Fatalf("step %s: expected at least 3 steps, got %d", step, len(body.Steps))
		}
		if len(body.Warnings) < 2 {
			t.Fatalf("step %s: expected at least 2 warnings, got %d", step, len(body.Warnings))
		}
	}
}

func TestSkillContentKeyWarnings(t *testing.T) {
	specify := SkillContent("specify", "demo-app", "en")
	if !strings.Contains(specify, "Do not choose frameworks") {
		t.Fatalf("specify must warn against tech/stack choices:\n%s", specify)
	}
	specifyPT := SkillContent("specify", "demo-app", "pt")
	if !strings.Contains(specifyPT, "Não escolha frameworks") {
		t.Fatalf("specify PT must warn against tech/stack:\n%s", specifyPT)
	}

	implement := SkillContent("implement", "demo-app", "en")
	if !strings.Contains(implement, "Do not implement multiple tasks") {
		t.Fatalf("implement must warn against multiple tasks:\n%s", implement)
	}
	implementPT := SkillContent("implement", "demo-app", "pt")
	if !strings.Contains(implementPT, "Não implemente várias tasks") {
		t.Fatalf("implement PT must warn one task at a time:\n%s", implementPT)
	}
}

func TestSkillContentFrontmatterShortDescription(t *testing.T) {
	skill := SkillContent("specify", "demo-app", "en")
	cmd := CommandContent("specify", "demo-app", "en")

	if !strings.HasPrefix(skill, "---\n") {
		t.Fatalf("SkillContent must have frontmatter:\n%s", skill)
	}
	if strings.HasPrefix(cmd, "---") {
		t.Fatalf("CommandContent must not have frontmatter:\n%s", cmd)
	}

	_, body := lookupSkillBody("en", "specify")
	wantDesc := "description: " + strconv.Quote(body.Summary)
	if !strings.Contains(skill, wantDesc) {
		t.Fatalf("expected short summary as description:\n%s", skill)
	}
	if strings.Count(skill, body.Steps[0]) < 1 {
		t.Fatal("expected steps in body")
	}
	// description line must not embed a full step list
	descLine := ""
	for _, line := range strings.Split(skill, "\n") {
		if strings.HasPrefix(line, "description: ") {
			descLine = line
			break
		}
	}
	if descLine == "" {
		t.Fatal("missing description line")
	}
	if strings.Contains(descLine, "## Steps") || strings.Contains(descLine, "1. Read") {
		t.Fatalf("description must stay short, got: %s", descLine)
	}
	if len(descLine) > 200 {
		t.Fatalf("description suspiciously long (%d chars): %s", len(descLine), descLine)
	}
}

func TestSkillContentUnknownLocaleFallsBackToRichEnglish(t *testing.T) {
	out := SkillContent("plan", "demo-app", "zh")
	_, enBody := lookupSkillBody("en", "plan")
	if !strings.Contains(out, "description: "+strconv.Quote(enBody.Summary)) {
		t.Fatalf("expected English summary on fallback:\n%s", out)
	}
	if !strings.Contains(out, "## Steps") || !strings.Contains(out, "## Warnings") || !strings.Contains(out, "## SDD flow") {
		t.Fatalf("expected rich English sections on fallback:\n%s", out)
	}
	if !strings.Contains(out, "**plan**") {
		t.Fatalf("expected plan highlighted in flow:\n%s", out)
	}
}
