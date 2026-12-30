package domain

import "fmt"

// Integration describes an AI assistant integration target.
type Integration struct {
	Key         string
	DisplayName string
	SkillsRoot  string
	Layout      IntegrationLayout
	// RulePath is the slash-separated path of the always-applied rule; empty when unsupported.
	RulePath string
	// HooksPath and GuardScriptPath are empty when the integration has no hook support.
	HooksPath       string
	GuardScriptPath string
}

// IntegrationLayout defines where skill files are installed.
type IntegrationLayout int

const (
	LayoutSkills IntegrationLayout = iota
	LayoutCommands
)

var integrations = []Integration{
	{
		Key:             "cursor-agent",
		DisplayName:     "Cursor",
		SkillsRoot:      ".cursor/skills",
		Layout:          LayoutSkills,
		RulePath:        ".cursor/rules/gospecify.mdc",
		HooksPath:       ".cursor/hooks.json",
		GuardScriptPath: ".cursor/hooks/gospecify-guard.sh",
	},
	{
		Key:         "copilot",
		DisplayName: "GitHub Copilot",
		SkillsRoot:  ".github/skills",
		Layout:      LayoutSkills,
	},
	{
		Key:         "claude",
		DisplayName: "Claude Code",
		SkillsRoot:  ".claude/skills",
		Layout:      LayoutSkills,
	},
	{
		Key:         "generic",
		DisplayName: "Generic (markdown commands)",
		SkillsRoot:  ".specify/commands",
		Layout:      LayoutCommands,
	},
}

// AllIntegrations returns supported integrations in display order.
func AllIntegrations() []Integration {
	out := make([]Integration, len(integrations))
	copy(out, integrations)
	return out
}

// IntegrationByKey resolves an integration by key.
func IntegrationByKey(key string) (Integration, error) {
	for _, i := range integrations {
		if i.Key == key {
			return i, nil
		}
	}
	return Integration{}, fmt.Errorf("unknown integration %q (run: gospecify integration list)", key)
}

// SkillNames returns SDD workflow skill/command names.
func SkillNames() []string {
	return []string{
		"constitution",
		"specify",
		"plan",
		"tasks",
		"implement",
		"converge",
	}
}
