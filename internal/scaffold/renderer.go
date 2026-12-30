package scaffold

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"text/template"
	"time"
)

//go:embed templates/*
var templateFS embed.FS

// TemplateData holds variables for markdown templates.
type TemplateData struct {
	ProjectName string
	FeatureSlug string
	Date        string
	Integration string
}

// NormalizeLocale returns a supported locale code, falling back to English.
func NormalizeLocale(locale string) string {
	switch locale {
	case "en", "es", "pt":
		return locale
	default:
		return "en"
	}
}

// RenderTemplate renders a named template file for the given locale.
func RenderTemplate(name, locale string, data TemplateData) (string, error) {
	locale = NormalizeLocale(locale)
	content, err := readLocaleTemplate(name, locale)
	if err != nil {
		return "", err
	}
	tmpl, err := template.New(name).Parse(string(content))
	if err != nil {
		return "", fmt.Errorf("parse template %s: %w", name, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template %s: %w", name, err)
	}
	return buf.String(), nil
}

func readLocaleTemplate(name, locale string) ([]byte, error) {
	paths := []string{
		path.Join("templates", "locales", locale, name),
	}
	if locale != "en" {
		paths = append(paths, path.Join("templates", "locales", "en", name))
	}
	var lastErr error
	for _, p := range paths {
		content, err := templateFS.ReadFile(p)
		if err == nil {
			return content, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("read template %s (locale %s): %w", name, locale, lastErr)
}

// SkillContent returns SKILL.md markdown with YAML frontmatter for LayoutSkills.
func SkillContent(step, projectName, locale string) string {
	return skillDocument(step, projectName, locale, true)
}

// CommandContent returns markdown for LayoutCommands (generic) without frontmatter.
func CommandContent(step, projectName, locale string) string {
	return skillDocument(step, projectName, locale, false)
}

func skillDocument(step, projectName, locale string, withFrontmatter bool) string {
	texts, body := lookupSkillBody(locale, step)
	skillName := NormalizeSkillDirName(step)

	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", skillName)
	fmt.Fprintf(&b, "%s: %s\n\n", texts.project, projectName)
	fmt.Fprintf(&b, "## %s\n\n%s\n\n", texts.instruction, body.Summary)
	if len(body.Steps) > 0 {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", texts.steps, formatBulletList(body.Steps))
	}
	if len(body.Warnings) > 0 {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", texts.warnings, formatWarningList(body.Warnings))
	}
	fmt.Fprintf(&b, "## %s\n\n%s\n\n", texts.flow, formatSDDFlow(step))
	fmt.Fprintf(&b, "## %s\n\n", texts.section)
	b.WriteString("- Constitution: .specify/constitution.md\n")
	b.WriteString("- Spec: .specify/specs/<feature>/spec.md\n")
	b.WriteString("- Plan: .specify/specs/<feature>/plan.md\n")
	b.WriteString("- Tasks: .specify/specs/<feature>/tasks.md\n")
	b.WriteString("- Convergence: .specify/specs/<feature>/CONVERGENCE.md\n")

	out := b.String()
	if withFrontmatter {
		return skillFrontmatter(skillName, body.Summary) + out
	}
	return out
}

func skillFrontmatter(name, description string) string {
	return fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n", name, yamlQuoted(description))
}

func yamlQuoted(s string) string {
	return strconv.Quote(s)
}

// ListIntegrationTemplateFiles returns embedded integration template paths for a layout key.
func ListIntegrationTemplateFiles(integrationKey string) ([]string, error) {
	prefix := path.Join("templates", "integrations", integrationKey)
	var files []string
	err := fs.WalkDir(templateFS, prefix, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		if integrationKey == "generic" {
			return nil, nil
		}
		return nil, err
	}
	return files, nil
}

// ReadEmbeddedFile reads a file from the embedded FS.
func ReadEmbeddedFile(rel string) ([]byte, error) {
	return templateFS.ReadFile(rel)
}

// NewTemplateData builds default template data.
func NewTemplateData(projectName, featureSlug, integration string) TemplateData {
	return TemplateData{
		ProjectName: projectName,
		FeatureSlug: featureSlug,
		Date:        time.Now().UTC().Format(time.RFC3339),
		Integration: integration,
	}
}

// NormalizeSkillDirName converts step to gospecify-<step> directory name.
func NormalizeSkillDirName(step string) string {
	return "gospecify-" + strings.TrimPrefix(step, "gospecify-")
}
