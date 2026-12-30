package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func newProject(t *testing.T, list, allowed string) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, ListPath, list)
	if allowed != "" {
		write(t, root, AllowPath, allowed)
	}
	return root
}

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func payload(t *testing.T, tool, file string) []byte {
	t.Helper()
	data, err := json.Marshal(map[string]any{"tool_name": tool, "tool_input": map[string]string{"file_path": file}})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestEvaluate(t *testing.T) {
	list := "# comment\n\ncore/**\n/setup/\nconf/secret.php\nvendor-*\napp/*.xml\n"
	root := newProject(t, list, "core/released\n")

	tests := []struct {
		name, tool, file string
		want             Reason
	}{
		{"file in protected dir", "Write", "core/a.php", Protected},
		{"absolute path", "Write", filepath.Join(root, "core", "a.php"), Protected},
		{"delete", "Delete", "setup/x/y.php", Protected},
		{"protected dir itself", "Write", "core", Protected},
		{"traversal", "Write", "extensions/../core/a.php", Protected},
		{"exact file", "Write", "conf/secret.php", Protected},
		{"wildcard dir", "Write", "vendor-x/lib.php", Protected},
		{"wildcard file", "Write", "app/model.xml", Protected},
		{"released", "Write", "core/released/a.php", Allowed},
		{"not listed", "Write", "extensions/a.php", Allowed},
		{"similar prefix", "Write", "core-utils/a.php", Allowed},
		{"outside project", "Write", filepath.Join(t.TempDir(), "core", "a.php"), Allowed},
		{"other tool", "Read", "core/a.php", Allowed},
		{"list", "Write", ListPath, SelfProtected},
		{"release file", "Write", AllowPath, SelfProtected},
		{"hooks.json", "Delete", ".cursor/hooks.json", SelfProtected},
		{"hook script", "Write", ".cursor/hooks/gospecify-guard.sh", SelfProtected},
	}
	for _, tt := range tests {
		got, err := Evaluate(root, payload(t, tt.tool, tt.file))
		if err != nil {
			t.Errorf("%s: %v", tt.name, err)
			continue
		}
		if got.Reason != tt.want {
			t.Errorf("%s: reason=%v want %v", tt.name, got.Reason, tt.want)
		}
	}
}

func TestEvaluateWithoutActiveEntriesAllowsEverything(t *testing.T) {
	for name, root := range map[string]string{
		"no list":       t.TempDir(),
		"only comments": newProject(t, "# core/\n\n", ""),
	} {
		got, err := Evaluate(root, []byte("not json"))
		if err != nil || got.Reason != Allowed {
			t.Errorf("%s: reason=%v err=%v", name, got.Reason, err)
		}
	}
}

func TestEvaluateFailsClosed(t *testing.T) {
	root := newProject(t, "core/\n", "")
	for name, input := range map[string]string{
		"invalid json": "{",
		"no tool name": `{"tool_input":{"file_path":"a"}}`,
		"no file path": `{"tool_name":"Write","tool_input":{}}`,
	} {
		if _, err := Evaluate(root, []byte(input)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if _, err := Evaluate(newProject(t, "core/[\n", ""), payload(t, "Write", "a.php")); err == nil {
		t.Error("invalid pattern: expected error")
	}
}

func TestEvaluateFollowsSymlinks(t *testing.T) {
	root := newProject(t, "core/\n", "")
	write(t, root, "core/a.php", "x")
	if err := os.Symlink(filepath.Join(root, "core"), filepath.Join(root, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	for _, file := range []string{"link/a.php", "link/new/file.php"} {
		got, err := Evaluate(root, payload(t, "Write", file))
		if err != nil || got.Reason != Protected {
			t.Errorf("%s: reason=%v err=%v", file, got.Reason, err)
		}
	}
}
