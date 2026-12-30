package scaffold

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gospecify/gospecify/internal/domain"
	"github.com/gospecify/gospecify/internal/guard"
)

const (
	hooksRel  = ".cursor/hooks.json"
	scriptRel = ".cursor/hooks/gospecify-guard.sh"
	ownHooks  = `{"version":1,"hooks":{"stop":[{"command":"./mine.sh"}]}}`
)

func TestInitCreatesGuard(t *testing.T) {
	root := initProject(t, "cursor-agent")

	var hooks struct {
		Version int `json:"version"`
		Hooks   map[string][]struct {
			Command    string `json:"command"`
			Matcher    string `json:"matcher"`
			FailClosed bool   `json:"failClosed"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(mustRead(t, filepath.Join(root, hooksRel))), &hooks); err != nil {
		t.Fatal(err)
	}
	entries := hooks.Hooks["preToolUse"]
	if hooks.Version != 1 || len(entries) != 1 {
		t.Fatalf("unexpected hooks: %+v", hooks)
	}
	if entries[0].Command != "sh "+scriptRel || entries[0].Matcher != "^(Write|Delete)$" || !entries[0].FailClosed {
		t.Fatalf("unexpected entry: %+v", entries[0])
	}
	if mustRead(t, filepath.Join(root, scriptRel)) != GuardScriptContent("en") {
		t.Fatal("unexpected script")
	}
	for _, line := range strings.Split(strings.TrimSpace(mustRead(t, filepath.Join(root, guard.ListPath))), "\n") {
		if !strings.HasPrefix(line, "#") {
			t.Fatalf("new list must not block anything: %q", line)
		}
	}
	if strings.Contains(mustRead(t, filepath.Join(root, ".specify", "managed.json")), guard.ListPath) {
		t.Fatal("protected-paths must not be a managed file")
	}
}

func TestGuardOnlyForCursor(t *testing.T) {
	for _, key := range []string{"copilot", "claude", "generic"} {
		root := initProject(t, key)
		if _, err := os.Stat(filepath.Join(root, guard.ListPath)); !os.IsNotExist(err) {
			t.Fatalf("%s must not create protected-paths: %v", key, err)
		}
	}
}

func TestProjectOwnedFilesSurviveForce(t *testing.T) {
	root := initProject(t, "cursor-agent")
	hooksPath := filepath.Join(root, hooksRel)
	listPath := filepath.Join(root, guard.ListPath)
	mustWrite(t, hooksPath, ownHooks)
	mustWrite(t, listPath, "core/\n")

	result := upgradeToPT(t, root, false, true)
	if slices.Contains(result.Paths, hooksRel) || slices.Contains(result.Paths, guard.ListPath) {
		t.Fatalf("paths=%v", result.Paths)
	}
	if err := RunInit(domain.InitOptions{
		ProjectName: "demo",
		TargetDir:   root,
		Integration: mustIntegration(t, "cursor-agent"),
		FeatureSlug: domain.DefaultFeatureSlug,
		Locale:      "en",
		Force:       true,
	}); err != nil {
		t.Fatal(err)
	}
	if mustRead(t, hooksPath) != ownHooks || mustRead(t, listPath) != "core/\n" {
		t.Fatal("hooks.json and protected-paths must never be overwritten")
	}
	if !HooksNotRegistered(root, mustIntegration(t, "cursor-agent")) {
		t.Fatal("expected missing guard to be reported")
	}
}

func TestInitKeepsExistingHooks(t *testing.T) {
	for _, force := range []bool{false, true} {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, ".cursor"), 0o755); err != nil {
			t.Fatal(err)
		}
		mustWrite(t, filepath.Join(root, hooksRel), ownHooks)
		if err := RunInit(domain.InitOptions{
			ProjectName: "demo",
			TargetDir:   root,
			Integration: mustIntegration(t, "cursor-agent"),
			FeatureSlug: domain.DefaultFeatureSlug,
			Locale:      "en",
			Force:       force,
		}); err != nil {
			t.Fatal(err)
		}
		upgradeToPT(t, root, false, true)
		if mustRead(t, filepath.Join(root, hooksRel)) != ownHooks {
			t.Fatalf("force=%v: existing hooks.json was overwritten", force)
		}
	}
}

func TestUpgradeAddsGuardToExistingProject(t *testing.T) {
	root := initProject(t, "cursor-agent")
	for _, rel := range []string{hooksRel, scriptRel, guard.ListPath, ".gitignore"} {
		if err := os.Remove(filepath.Join(root, rel)); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{hooksRel, scriptRel, guard.ListPath, ".gitignore"}

	dry := upgradeToPT(t, root, true, false)
	for _, rel := range want {
		if !slices.Contains(dry.Paths, rel) {
			t.Fatalf("dry-run missing %s: %v", rel, dry.Paths)
		}
		if _, err := os.Stat(filepath.Join(root, rel)); !os.IsNotExist(err) {
			t.Fatalf("dry-run created %s", rel)
		}
	}

	upgradeToPT(t, root, false, false)
	for _, rel := range want {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
	}
	if HooksNotRegistered(root, mustIntegration(t, "cursor-agent")) {
		t.Fatal("generated hooks.json registers the guard")
	}
}

// runScript executes the generated hook with a controlled PATH and HOME.
func runScript(t *testing.T, locale, list, path string) string {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh unavailable")
	}
	grep, err := exec.LookPath("grep")
	if err != nil {
		t.Skip("grep unavailable")
	}
	tools := t.TempDir()
	for name, target := range map[string]string{"grep": grep, "cat": "/bin/cat"} {
		if err := os.Symlink(target, filepath.Join(tools, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".specify"), 0o755); err != nil {
		t.Fatal(err)
	}
	if list != "" {
		mustWrite(t, filepath.Join(root, guard.ListPath), list)
	}
	mustWrite(t, filepath.Join(root, "guard.sh"), GuardScriptContent(locale))

	cmd := exec.Command(sh, "guard.sh")
	cmd.Dir = root
	cmd.Env = []string{"PATH=" + path + string(os.PathListSeparator) + tools, "HOME=" + t.TempDir()}
	cmd.Stdin = strings.NewReader(`{"tool_name":"Write"}`)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("script failed: %v", err)
	}
	var response struct {
		Permission string `json:"permission"`
	}
	if err := json.Unmarshal(out, &response); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	return response.Permission
}

func TestGuardScriptWithoutBinary(t *testing.T) {
	empty := t.TempDir()
	for _, locale := range []string{"en", "pt", "es"} {
		if got := runScript(t, locale, "", empty); got != "allow" {
			t.Errorf("%s, no list: %s", locale, got)
		}
		if got := runScript(t, locale, ProtectedPathsContent(locale)+"\r\n", empty); got != "allow" {
			t.Errorf("%s, commented list: %s", locale, got)
		}
		if got := runScript(t, locale, "# x\ncore/\n", empty); got != "deny" {
			t.Errorf("%s, active list without gospecify: %s", locale, got)
		}
	}
}
