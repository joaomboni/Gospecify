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

type skillTexts struct {
	instruction string
	project     string
	section     string
	defaultDesc string
}

var skillLocales = map[string]skillTexts{
	"en": {
		instruction: "Instruction",
		project:     "Project",
		section:     "SDD artifact paths",
		defaultDesc: "Follow the SDD workflow for this project.",
	},
	"pt": {
		instruction: "Instrução",
		project:     "Projeto",
		section:     "Caminhos dos artefatos SDD",
		defaultDesc: "Siga o fluxo SDD deste projeto.",
	},
	"es": {
		instruction: "Instrucción",
		project:     "Proyecto",
		section:     "Rutas de artefactos SDD",
		defaultDesc: "Sigue el flujo SDD de este proyecto.",
	},
}

var skillCommands = map[string]map[string]string{
	"en": {
		"constitution": "Create or update .specify/constitution.md with project principles.",
		"specify":      "Define what to build in .specify/specs/<feature>/spec.md (what and why, no tech).",
		"plan":         "Create technical plan in .specify/specs/<feature>/plan.md.",
		"tasks":        "Break down plan into atomic tasks in .specify/specs/<feature>/tasks.md.",
		"implement":    "Execute tasks one at a time; do not skip ahead.",
		"converge":     "Compare implementation against spec, plan, and tasks; list gaps.",
	},
	"pt": {
		"constitution": "Crie ou atualize .specify/constitution.md com os princípios do projeto.",
		"specify":      "Defina o que construir em .specify/specs/<feature>/spec.md (o quê e por quê, sem tech).",
		"plan":         "Crie o plano técnico em .specify/specs/<feature>/plan.md.",
		"tasks":        "Quebre o plano em tarefas atômicas em .specify/specs/<feature>/tasks.md.",
		"implement":    "Execute as tarefas uma de cada vez; não pule etapas.",
		"converge":     "Compare a implementação com spec, plan e tasks; liste lacunas.",
	},
	"es": {
		"constitution": "Crea o actualiza .specify/constitution.md con los principios del proyecto.",
		"specify":      "Define qué construir en .specify/specs/<feature>/spec.md (qué y por qué, sin tech).",
		"plan":         "Crea el plan técnico en .specify/specs/<feature>/plan.md.",
		"tasks":        "Desglosa el plan en tareas atómicas en .specify/specs/<feature>/tasks.md.",
		"implement":    "Ejecuta las tareas una a la vez; no te adelantes.",
		"converge":     "Compara la implementación con spec, plan y tasks; lista brechas.",
	},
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
	locale = NormalizeLocale(locale)
	texts := skillLocales[locale]
	commands := skillCommands[locale]
	if commands == nil {
		texts = skillLocales["en"]
		commands = skillCommands["en"]
	}

	desc, ok := commands[step]
	if !ok {
		desc = texts.defaultDesc
	}

	skillName := NormalizeSkillDirName(step)
	body := fmt.Sprintf(`# %s

%s: %s

## %s

%s

## %s

- Constitution: .specify/constitution.md
- Spec: .specify/specs/<feature>/spec.md
- Plan: .specify/specs/<feature>/plan.md
- Tasks: .specify/specs/<feature>/tasks.md
`, skillName, texts.project, projectName, texts.instruction, desc, texts.section)

	if withFrontmatter {
		return skillFrontmatter(skillName, desc) + body
	}
	return body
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
