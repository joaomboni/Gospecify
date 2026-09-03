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
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/gospecify")
	cmd.Dir = moduleRoot(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Skipf("go build unavailable: %v\n%s", err, out)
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
	for _, args := range [][]string{{"--help"}, {"init", "--help"}, {"lang", "set", "--help"}} {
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
