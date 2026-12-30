package scaffold

import (
	"fmt"
	"strings"
)

type ruleTexts struct {
	description string
	title       string
	items       []string
}

var ruleLocales = map[string]ruleTexts{
	"en": {
		description: "Project constitution and SDD artifacts (GoSpecify)",
		title:       "Project governance",
		items: []string{
			"Before changing code, read `.specify/constitution.md` and follow it, even outside the `gospecify-*` skills.",
			"If a request conflicts with the constitution, stop and tell the user before proceeding.",
			"When working on a feature, use its `spec.md`, `plan.md`, and `tasks.md` in `.specify/specs/<feature>/` as the source of truth.",
			"If a hook blocks an edit (`.specify/protected-paths`), stop and explain why the change is needed; never work around it through the terminal.",
		},
	},
	"pt": {
		description: "Constitution do projeto e artefatos SDD (GoSpecify)",
		title:       "Governança do projeto",
		items: []string{
			"Antes de alterar código, leia `.specify/constitution.md` e siga-a, mesmo fora das skills `gospecify-*`.",
			"Se um pedido conflitar com a constitution, pare e avise o usuário antes de prosseguir.",
			"Ao trabalhar em uma feature, use `spec.md`, `plan.md` e `tasks.md` em `.specify/specs/<feature>/` como fonte da verdade.",
			"Se um hook bloquear uma edição (`.specify/protected-paths`), pare e explique por que a mudança é necessária; nunca contorne pelo terminal.",
		},
	},
	"es": {
		description: "Constitution del proyecto y artefactos SDD (GoSpecify)",
		title:       "Gobernanza del proyecto",
		items: []string{
			"Antes de cambiar código, lee `.specify/constitution.md` y síguela, incluso fuera de las skills `gospecify-*`.",
			"Si una petición entra en conflicto con la constitution, detente y avisa al usuario antes de continuar.",
			"Al trabajar en una feature, usa `spec.md`, `plan.md` y `tasks.md` en `.specify/specs/<feature>/` como fuente de la verdad.",
			"Si un hook bloquea una edición (`.specify/protected-paths`), detente y explica por qué es necesario el cambio; nunca lo evites usando la terminal.",
		},
	},
}

// RuleContent returns the always-applied rule that points the assistant to the constitution.
func RuleContent(projectName, locale string) string {
	texts := ruleLocales[NormalizeLocale(locale)]

	var b strings.Builder
	fmt.Fprintf(&b, "---\ndescription: %s\nalwaysApply: true\n---\n\n", yamlQuoted(texts.description))
	fmt.Fprintf(&b, "# %s — %s\n\n", texts.title, projectName)
	fmt.Fprintf(&b, "%s\n", formatWarningList(texts.items))
	return b.String()
}
