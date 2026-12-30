// Package guard decides whether an AI agent may edit a file of the project.
package guard

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// ListPath is the project-owned list of paths the agent must not edit.
	ListPath = ".specify/protected-paths"
	// AllowPath is the local, unversioned list of temporary releases.
	AllowPath = ".specify/local/allowed-paths"
)

// selfProtected keeps the agent from disabling the protection. It cannot be released.
var selfProtected = []string{ListPath, ".specify/local", ".cursor/hooks.json", ".cursor/hooks"}

// Reason explains why an edit was denied.
type Reason int

const (
	// Allowed means the edit may proceed.
	Allowed Reason = iota
	// Protected means the path is listed in ListPath.
	Protected
	// SelfProtected means the path belongs to the protection itself.
	SelfProtected
)

// Decision is the result of evaluating a tool call.
type Decision struct {
	Reason Reason
	Tool   string
	// Path is relative to the project root, with forward slashes.
	Path string
}

type toolCall struct {
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		FilePath string `json:"file_path"`
		Path     string `json:"path"`
	} `json:"tool_input"`
}

// Evaluate checks a preToolUse payload against the project lists.
// Without active entries in ListPath everything is allowed. Any error must be treated as a denial.
func Evaluate(projectRoot string, payload []byte) (Decision, error) {
	rules, err := readList(projectRoot, ListPath)
	if err != nil || len(rules) == 0 {
		return Decision{}, err
	}

	var call toolCall
	if err := json.Unmarshal(payload, &call); err != nil {
		return Decision{}, fmt.Errorf("parse hook input: %w", err)
	}
	switch call.ToolName {
	case "Write", "Delete":
	case "":
		return Decision{}, errors.New("hook input has no tool_name")
	default:
		return Decision{}, nil
	}

	target := call.ToolInput.FilePath
	if target == "" {
		target = call.ToolInput.Path
	}
	if target == "" {
		return Decision{}, fmt.Errorf("hook input for %s has no file_path", call.ToolName)
	}

	allowed, err := readList(projectRoot, AllowPath)
	if err != nil {
		return Decision{}, err
	}

	for _, rel := range relativeForms(projectRoot, target) {
		decision := Decision{Tool: call.ToolName, Path: rel}
		if own, err := covered(rel, selfProtected); err != nil || own {
			decision.Reason = SelfProtected
			return decision, err
		}
		protected, err := covered(rel, rules)
		if err != nil {
			return Decision{}, err
		}
		if !protected {
			continue
		}
		released, err := covered(rel, allowed)
		if err != nil {
			return Decision{}, err
		}
		if !released {
			decision.Reason = Protected
			return decision, nil
		}
	}
	return Decision{}, nil
}

// readList returns the active entries of a list file; a missing file yields none.
func readList(projectRoot, rel string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(projectRoot, filepath.FromSlash(rel)))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}

	var entries []string
	for _, line := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.ReplaceAll(line, `\`, "/")
		line = strings.TrimSuffix(strings.TrimSuffix(line, "/**"), "/*")
		entries = append(entries, path.Clean(strings.TrimLeft(line, "/")))
	}
	return entries, nil
}

// relativeForms returns the target as written and with symlinks resolved,
// relative to the project root. Forms outside the project are omitted.
func relativeForms(projectRoot, target string) []string {
	if !filepath.IsAbs(target) {
		target = filepath.Join(projectRoot, target)
	}
	target = filepath.Clean(target)

	var forms []string
	add := func(root, file string) {
		rel, err := filepath.Rel(root, file)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return
		}
		rel = filepath.ToSlash(rel)
		if len(forms) == 0 || forms[0] != rel {
			forms = append(forms, rel)
		}
	}
	add(projectRoot, target)
	add(resolveSymlinks(projectRoot), resolveSymlinks(target))
	return forms
}

// resolveSymlinks resolves the longest existing prefix, so files yet to be created are covered too.
func resolveSymlinks(file string) string {
	rest := ""
	for current := file; ; {
		if resolved, err := filepath.EvalSymlinks(current); err == nil {
			return filepath.Join(resolved, rest)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return file
		}
		rest = filepath.Join(filepath.Base(current), rest)
		current = parent
	}
}

// covered reports whether rel, or one of its parent directories, matches an entry.
func covered(rel string, entries []string) (bool, error) {
	foldCase := runtime.GOOS == "windows" || runtime.GOOS == "darwin"
	if foldCase {
		rel = strings.ToLower(rel)
	}
	segments := strings.Split(rel, "/")
	for _, entry := range entries {
		if foldCase {
			entry = strings.ToLower(entry)
		}
		if entry == "." {
			return true, nil
		}
		for i := 1; i <= len(segments); i++ {
			prefix := strings.Join(segments[:i], "/")
			matched, err := path.Match(entry, prefix)
			if err != nil {
				return false, fmt.Errorf("invalid pattern %q: %w", entry, err)
			}
			if matched || entry == prefix {
				return true, nil
			}
		}
	}
	return false, nil
}
