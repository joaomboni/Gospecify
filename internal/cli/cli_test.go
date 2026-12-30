package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gospecify/gospecify/internal/config"
)

func buildTestBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "gospecify")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/gospecify")
	cmd.Dir = moduleRoot(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
}

func TestHelp(t *testing.T) {
	bin := buildTestBinary(t)
	for _, args := range [][]string{{"--help"}, {"init", "--help"}, {"lang", "set", "--help"}, {"upgrade-skills", "--help"}} {
		cmd := exec.Command(bin, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("args=%v err=%v out=%s", args, err, out)
		}
	}
}

func TestInitNonInteractive(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	cmd := exec.Command(bin, "init", "test-proj", "--non-interactive", "--integration", "cursor-agent")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}

	paths := []string{
		"test-proj/.specify/constitution.md",
		"test-proj/.specify/config.toml",
		"test-proj/.specify/specs/feature-inicial/spec.md",
		"test-proj/.specify/specs/feature-inicial/plan.md",
		"test-proj/.specify/specs/feature-inicial/tasks.md",
		"test-proj/.specify/managed.json",
		"test-proj/.cursor/skills/gospecify-specify/SKILL.md",
		"test-proj/.gitignore",
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing %s: %v", p, err)
		}
	}

	skill, err := os.ReadFile("test-proj/.cursor/skills/gospecify-specify/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(skill)
	if !strings.HasPrefix(text, "---\n") {
		t.Fatalf("expected YAML frontmatter in SKILL.md: %s", text)
	}
	if !strings.Contains(text, "name: gospecify-specify\n") {
		t.Fatalf("expected skill name in frontmatter: %s", text)
	}
	if !strings.Contains(text, "description: ") {
		t.Fatalf("expected description in frontmatter: %s", text)
	}
}

func TestInitPortuguese(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	cmd := exec.Command(bin, "--lang", "pt", "init", "pt-proj", "--non-interactive", "--integration", "generic")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "inicializado com sucesso") {
		t.Fatalf("expected Portuguese output, got:\n%s", out)
	}
}

func TestInvalidLang(t *testing.T) {
	bin := buildTestBinary(t)
	cmd := exec.Command(bin, "--lang", "xx", "integration", "list")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(string(out), "xx") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestLangSetAndShow(t *testing.T) {
	bin := buildTestBinary(t)
	cfgDir := t.TempDir()

	set := exec.Command(bin, "lang", "set", "es")
	set.Env = append(os.Environ(), "GOSPECIFY_CONFIG_DIR="+cfgDir)
	if out, err := set.CombinedOutput(); err != nil {
		t.Fatalf("lang set: %v\n%s", err, out)
	}

	config.SetConfigDirForTests(cfgDir)
	t.Cleanup(config.ResetConfigDirForTests)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Lang != "es" {
		t.Fatalf("config lang=%q", cfg.Lang)
	}

	show := exec.Command(bin, "lang", "show")
	show.Env = append(os.Environ(), "GOSPECIFY_CONFIG_DIR="+cfgDir)
	out, err := show.CombinedOutput()
	if err != nil {
		t.Fatalf("lang show: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "es") {
		t.Fatalf("expected es in output: %s", out)
	}
}

func TestInitExistingSpecifyWithoutForce(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	first := exec.Command(bin, "init", "dup", "--non-interactive", "--integration", "generic")
	if out, err := first.CombinedOutput(); err != nil {
		t.Fatalf("first init: %v\n%s", err, out)
	}

	second := exec.Command(bin, "init", "dup", "--non-interactive", "--integration", "generic")
	out, err := second.CombinedOutput()
	if err == nil {
		t.Fatal("expected failure without --force")
	}
	combined := string(out)
	if !strings.Contains(combined, "already exists") && !strings.Contains(combined, "já existe") && !strings.Contains(combined, "ya existe") {
		t.Fatalf("unexpected output: %s", combined)
	}
}

func TestIntegrationList(t *testing.T) {
	bin := buildTestBinary(t)
	cmd := exec.Command(bin, "integration", "list")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	text := string(out)
	for _, key := range []string{"cursor-agent", "copilot", "claude", "generic"} {
		if !strings.Contains(text, key) {
			t.Fatalf("missing integration %s in:\n%s", key, text)
		}
	}
}

func TestCreateFeatNonInteractive(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	init := exec.Command(bin, "init", "app", "--non-interactive", "--integration", "generic")
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}

	if err := os.Chdir("app"); err != nil {
		t.Fatal(err)
	}

	create := exec.Command(bin, "--lang", "pt", "create-feat", "--non-interactive", "--feature", "continuaProjeto")
	out, err := create.CombinedOutput()
	if err != nil {
		t.Fatalf("create-feat failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "sucesso") {
		t.Fatalf("expected Portuguese success message: %s", out)
	}

	paths := []string{
		".specify/specs/feature-continuaprojeto/spec.md",
		".specify/specs/feature-continuaprojeto/plan.md",
		".specify/specs/feature-continuaprojeto/tasks.md",
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("missing %s: %v", p, err)
		}
	}
}

func TestCreateFeatNotInProject(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	cmd := exec.Command(bin, "create-feat", "--non-interactive", "--feature", "x")
	cmd.Dir = work
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected error outside project")
	}
	if !strings.Contains(string(out), ".specify") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestUpgradeSkillsNotInProject(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	cmd := exec.Command(bin, "upgrade-skills")
	cmd.Dir = work
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("expected error outside project")
	}
	if !strings.Contains(string(out), ".specify") {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestUpgradeSkillsDryRunCLI(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	init := exec.Command(bin, "--lang", "en", "init", "app", "--non-interactive", "--integration", "cursor-agent")
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}
	if err := os.Chdir("app"); err != nil {
		t.Fatal(err)
	}

	skillPath := filepath.Join(".cursor", "skills", "gospecify-specify", "SKILL.md")
	before, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}

	dry := exec.Command(bin, "--lang", "pt", "upgrade-skills", "--dry-run")
	out, err := dry.CombinedOutput()
	if err != nil {
		t.Fatalf("upgrade-skills --dry-run failed: %v\n%s", err, out)
	}
	text := string(out)
	if !strings.Contains(text, "Dry run") && !strings.Contains(text, "dry run") {
		// en/pt/es titles include "Dry run"
		if !strings.Contains(text, "Would update") && !strings.Contains(text, "Seriam atualizados") && !strings.Contains(text, "Se actualizarían") {
			t.Fatalf("expected dry-run messaging: %s", text)
		}
	}
	if !strings.Contains(text, ".cursor/skills/gospecify-specify/SKILL.md") {
		t.Fatalf("expected skill path in dry-run output: %s", text)
	}

	after, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("dry-run must not modify SKILL.md")
	}
}

func TestUpgradeSkillsRestoresFrontmatter(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	orig, _ := os.Getwd()
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(orig) })

	init := exec.Command(bin, "init", "app", "--non-interactive", "--integration", "cursor-agent")
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}
	if err := os.Chdir("app"); err != nil {
		t.Fatal(err)
	}

	constitutionPath := filepath.Join(".specify", "constitution.md")
	specPath := filepath.Join(".specify", "specs", "feature-inicial", "spec.md")
	constitutionBefore, err := os.ReadFile(constitutionPath)
	if err != nil {
		t.Fatal(err)
	}
	specBefore, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}

	skillPath := filepath.Join(".cursor", "skills", "gospecify-specify", "SKILL.md")
	if err := os.WriteFile(skillPath, []byte("# stale skill without frontmatter\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Without --force the edited file is reported and kept.
	skip := exec.Command(bin, "--lang", "pt", "upgrade-skills")
	skipOut, err := skip.CombinedOutput()
	if err != nil {
		t.Fatalf("upgrade-skills failed: %v\n%s", err, skipOut)
	}
	if !strings.Contains(string(skipOut), "Pulados") || !strings.Contains(string(skipOut), "--force") {
		t.Fatalf("expected skipped file and --force hint: %s", skipOut)
	}
	kept, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != "# stale skill without frontmatter\n" {
		t.Fatalf("edited skill must be kept without --force: %s", kept)
	}

	up := exec.Command(bin, "--lang", "pt", "upgrade-skills", "--force")
	out, err := up.CombinedOutput()
	if err != nil {
		t.Fatalf("upgrade-skills failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "atualizados com sucesso") {
		t.Fatalf("expected Portuguese success: %s", out)
	}

	skill, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(skill)
	if !strings.HasPrefix(text, "---\n") {
		t.Fatalf("expected frontmatter after upgrade: %s", text)
	}
	if !strings.Contains(text, "name: gospecify-specify\n") {
		t.Fatalf("expected skill name: %s", text)
	}
	if !strings.Contains(text, "Instrução") {
		t.Fatalf("expected Portuguese skill body: %s", text)
	}

	constitutionAfter, err := os.ReadFile(constitutionPath)
	if err != nil {
		t.Fatal(err)
	}
	specAfter, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(constitutionAfter) != string(constitutionBefore) {
		t.Fatal("constitution.md must remain unchanged")
	}
	if string(specAfter) != string(specBefore) {
		t.Fatal("specs must remain unchanged")
	}
}

func TestGuardCLI(t *testing.T) {
	bin := buildTestBinary(t)
	work := t.TempDir()
	init := exec.Command(bin, "init", "app", "--non-interactive", "--integration", "cursor-agent")
	init.Dir = work
	if out, err := init.CombinedOutput(); err != nil {
		t.Fatalf("init failed: %v\n%s", err, out)
	}
	app := filepath.Join(work, "app")
	if err := os.WriteFile(filepath.Join(app, ".specify", "protected-paths"), []byte("core/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Run the hook exactly as registered in hooks.json.
	run := func(file string) string {
		t.Helper()
		hook := exec.Command("sh", ".cursor/hooks/gospecify-guard.sh")
		hook.Dir = app
		hook.Env = append(os.Environ(), "PATH="+filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
		hook.Stdin = strings.NewReader(`{"tool_name":"Write","tool_input":{"file_path":"` + file + `"}}`)
		out, err := hook.Output()
		if err != nil {
			t.Fatalf("hook failed: %v", err)
		}
		return string(out)
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh unavailable")
	}

	if out := run("core/a.php"); !strings.Contains(out, `"permission":"deny"`) || !strings.Contains(out, "core/a.php") {
		t.Fatalf("expected deny: %s", out)
	}
	if out := run("src/a.php"); strings.TrimSpace(out) != `{"permission":"allow"}` {
		t.Fatalf("expected allow: %s", out)
	}
	if out := run(".cursor/hooks.json"); !strings.Contains(out, `"permission":"deny"`) {
		t.Fatalf("hooks.json must be protected: %s", out)
	}
}
