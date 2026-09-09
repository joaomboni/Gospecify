package scaffold

import (
	"fmt"
	"strings"
)

type skillTexts struct {
	instruction string
	project     string
	steps       string
	warnings    string
	flow        string
	section     string
	defaultDesc string
}

type skillBody struct {
	Summary  string
	Steps    []string
	Warnings []string
}

var skillLocales = map[string]skillTexts{
	"en": {
		instruction: "Instruction",
		project:     "Project",
		steps:       "Steps",
		warnings:    "Warnings",
		flow:        "SDD flow",
		section:     "SDD artifact paths",
		defaultDesc: "Follow the SDD workflow for this project.",
	},
	"pt": {
		instruction: "Instrução",
		project:     "Projeto",
		steps:       "Passos",
		warnings:    "Avisos",
		flow:        "Fluxo SDD",
		section:     "Caminhos dos artefatos SDD",
		defaultDesc: "Siga o fluxo SDD deste projeto.",
	},
	"es": {
		instruction: "Instrucción",
		project:     "Proyecto",
		steps:       "Pasos",
		warnings:    "Avisos",
		flow:        "Flujo SDD",
		section:     "Rutas de artefactos SDD",
		defaultDesc: "Sigue el flujo SDD de este proyecto.",
	},
}

var sddFlowSteps = []string{
	"constitution",
	"specify",
	"plan",
	"tasks",
	"implement",
	"converge",
}

var skillBodies = map[string]map[string]skillBody{
	"en": {
		"constitution": {
			Summary: "Create or update .specify/constitution.md with durable project principles.",
			Steps: []string{
				"Read the current repository context and existing .specify/constitution.md if present.",
				"Capture stable principles: quality, security, testing, dependencies, and SDD rules for this project.",
				"Write only governance that should survive across features — not a single feature brief.",
				"Keep the document short enough that every feature can follow it.",
			},
			Warnings: []string{
				"Do not mix one-off feature requirements into the constitution.",
				"Do not start coding or drafting a feature spec in this phase.",
			},
		},
		"specify": {
			Summary: "Define what to build in .specify/specs/<feature>/spec.md (what and why, no tech).",
			Steps: []string{
				"Read .specify/constitution.md and clarify the user goal in business language.",
				"Write the problem, user stories, acceptance criteria, and out of scope.",
				"Keep criteria testable and free of stack or implementation choices.",
				"Stop when the spec answers what/why — do not open plan.md yet.",
			},
			Warnings: []string{
				"Do not choose frameworks, libraries, schemas, or file layouts in the spec.",
				"Do not skip ahead to plan, tasks, or code in the same pass.",
			},
		},
		"plan": {
			Summary: "Create the technical plan in .specify/specs/<feature>/plan.md aligned to the approved spec.",
			Steps: []string{
				"Read the feature spec.md and constitution before proposing tech.",
				"Describe stack, architecture, affected files, and how the plan implements each acceptance criterion.",
				"Note risks and test strategy at a technical level.",
				"Stop when the plan is reviewable — do not implement yet.",
			},
			Warnings: []string{
				"Do not reopen or silently expand the spec scope without explicit agreement.",
				"Do not write production code or mark tasks done in this phase.",
			},
		},
		"tasks": {
			Summary: "Break the plan into atomic, verifiable tasks in .specify/specs/<feature>/tasks.md.",
			Steps: []string{
				"Read plan.md and derive small tasks that map to the plan sections.",
				"Make each task checkable (one clear outcome).",
				"Order tasks so the project stays buildable as work progresses.",
				"Do not start implementation until tasks are reviewed.",
			},
			Warnings: []string{
				"Do not merge implementation work into the tasks file.",
				"Avoid mega-tasks that hide multiple responsibilities.",
			},
		},
		"implement": {
			Summary: "Execute tasks one at a time; do not skip ahead.",
			Steps: []string{
				"Pick exactly one unchecked task from tasks.md.",
				"Follow constitution and the feature plan while implementing that task only.",
				"Validate the task outcome (tests or manual check as appropriate).",
				"Mark the task done, then stop or take the next single task.",
			},
			Warnings: []string{
				"Do not implement multiple tasks in one pass.",
				"Do not ignore constitution or jump to unplanned work.",
			},
		},
		"converge": {
			Summary: "Compare implementation against spec, plan, and tasks; list gaps.",
			Steps: []string{
				"Re-read spec acceptance criteria, plan decisions, and tasks status.",
				"Inspect the implementation for each criterion and note evidence.",
				"List gaps, mismatches, and missing tests explicitly.",
				"Propose only the follow-ups needed to close gaps — do not invent new scope.",
			},
			Warnings: []string{
				"Do not mark the feature done without evidence against the spec.",
				"Do not quietly expand scope during convergence.",
			},
		},
	},
	"pt": {
		"constitution": {
			Summary: "Crie ou atualize .specify/constitution.md com princípios estáveis do projeto.",
			Steps: []string{
				"Leia o contexto do repositório e a constitution atual, se existir.",
				"Capture princípios duráveis: qualidade, segurança, testes, dependências e regras SDD deste projeto.",
				"Escreva só governança que sobreviva entre features — não o brief de uma feature.",
				"Mantenha o documento curto o bastante para toda feature seguir.",
			},
			Warnings: []string{
				"Não misture requisitos pontuais de uma feature na constitution.",
				"Não comece a codar nem a redigir a spec da feature nesta fase.",
			},
		},
		"specify": {
			Summary: "Defina o que construir em .specify/specs/<feature>/spec.md (o quê e por quê, sem tech).",
			Steps: []string{
				"Leia .specify/constitution.md e esclareça o objetivo em linguagem de negócio.",
				"Escreva problema, histórias de usuário, critérios de aceite e fora de escopo.",
				"Mantenha critérios testáveis e livres de stack ou decisões de implementação.",
				"Pare quando a spec responder o quê/por quê — não abra plan.md ainda.",
			},
			Warnings: []string{
				"Não escolha frameworks, bibliotecas, schemas ou layout de arquivos na spec.",
				"Não pule para plan, tasks ou código no mesmo passo.",
			},
		},
		"plan": {
			Summary: "Crie o plano técnico em .specify/specs/<feature>/plan.md alinhado à spec aprovada.",
			Steps: []string{
				"Leia a spec.md da feature e a constitution antes de propor tech.",
				"Descreva stack, arquitetura, arquivos afetados e como o plan cobre cada critério de aceite.",
				"Anote riscos e estratégia de testes em nível técnico.",
				"Pare quando o plan estiver revisável — não implemente ainda.",
			},
			Warnings: []string{
				"Não reabra nem expanda o escopo da spec sem acordo explícito.",
				"Não escreva código de produção nem marque tasks como feitas nesta fase.",
			},
		},
		"tasks": {
			Summary: "Quebre o plan em tarefas atômicas e verificáveis em .specify/specs/<feature>/tasks.md.",
			Steps: []string{
				"Leia plan.md e derive tarefas pequenas alinhadas às seções do plan.",
				"Torne cada tarefa checável (um resultado claro).",
				"Ordene as tarefas para o projeto permanecer construível ao avançar.",
				"Não inicie a implementação até as tasks serem revisadas.",
			},
			Warnings: []string{
				"Não misture trabalho de implementação no arquivo de tasks.",
				"Evite mega-tarefas que escondam várias responsabilidades.",
			},
		},
		"implement": {
			Summary: "Execute as tarefas uma de cada vez; não pule etapas.",
			Steps: []string{
				"Escolha exatamente uma task não marcada em tasks.md.",
				"Siga a constitution e o plan da feature ao implementar só essa task.",
				"Valide o resultado (testes ou verificação adequada).",
				"Marque a task como feita e pare, ou pegue a próxima única task.",
			},
			Warnings: []string{
				"Não implemente várias tasks de uma vez.",
				"Não ignore a constitution nem salte para trabalho não planejado.",
			},
		},
		"converge": {
			Summary: "Compare a implementação com spec, plan e tasks; liste lacunas.",
			Steps: []string{
				"Releia critérios de aceite, decisões do plan e status das tasks.",
				"Inspecione a implementação por critério e anote evidências.",
				"Liste lacunas, divergências e testes faltantes de forma explícita.",
				"Proponha só os follow-ups necessários — não invente escopo novo.",
			},
			Warnings: []string{
				"Não considere a feature pronta sem evidência contra a spec.",
				"Não expanda o escopo em silêncio durante a convergência.",
			},
		},
	},
	"es": {
		"constitution": {
			Summary: "Crea o actualiza .specify/constitution.md con principios estables del proyecto.",
			Steps: []string{
				"Lee el contexto del repositorio y la constitution actual, si existe.",
				"Captura principios duraderos: calidad, seguridad, pruebas, dependencias y reglas SDD de este proyecto.",
				"Escribe solo gobernanza que sobreviva entre features — no el brief de una feature.",
				"Mantén el documento lo bastante corto para que cada feature lo siga.",
			},
			Warnings: []string{
				"No mezcles requisitos puntuales de una feature en la constitution.",
				"No empieces a programar ni a redactar la spec de la feature en esta fase.",
			},
		},
		"specify": {
			Summary: "Define qué construir en .specify/specs/<feature>/spec.md (qué y por qué, sin tech).",
			Steps: []string{
				"Lee .specify/constitution.md y aclara el objetivo en lenguaje de negocio.",
				"Escribe el problema, historias de usuario, criterios de aceptación y fuera de alcance.",
				"Mantén criterios verificables y libres de stack o decisiones de implementación.",
				"Detente cuando la spec responda qué/por qué — no abras plan.md todavía.",
			},
			Warnings: []string{
				"No elijas frameworks, librerías, schemas ni layout de archivos en la spec.",
				"No saltes a plan, tasks o código en el mismo paso.",
			},
		},
		"plan": {
			Summary: "Crea el plan técnico en .specify/specs/<feature>/plan.md alineado a la spec aprobada.",
			Steps: []string{
				"Lee la spec.md de la feature y la constitution antes de proponer tech.",
				"Describe stack, arquitectura, archivos afectados y cómo el plan cubre cada criterio.",
				"Anota riesgos y estrategia de pruebas a nivel técnico.",
				"Detente cuando el plan sea revisable — no implementes aún.",
			},
			Warnings: []string{
				"No reabras ni amplíes el alcance de la spec sin acuerdo explícito.",
				"No escribas código de producción ni marques tasks como hechas en esta fase.",
			},
		},
		"tasks": {
			Summary: "Desglosa el plan en tareas atómicas y verificables en .specify/specs/<feature>/tasks.md.",
			Steps: []string{
				"Lee plan.md y deriva tareas pequeñas alineadas a las secciones del plan.",
				"Haz cada tarea verificable (un resultado claro).",
				"Ordena las tareas para que el proyecto siga siendo construible.",
				"No inicies la implementación hasta revisar las tasks.",
			},
			Warnings: []string{
				"No mezcles trabajo de implementación en el archivo de tasks.",
				"Evita mega-tareas que oculten varias responsabilidades.",
			},
		},
		"implement": {
			Summary: "Ejecuta las tareas una a la vez; no te adelantes.",
			Steps: []string{
				"Elige exactamente una task sin marcar en tasks.md.",
				"Sigue la constitution y el plan de la feature al implementar solo esa task.",
				"Valida el resultado (pruebas o verificación adecuada).",
				"Marca la task como hecha y detente, o toma la siguiente única task.",
			},
			Warnings: []string{
				"No implementes varias tasks de una vez.",
				"No ignores la constitution ni saltes a trabajo no planificado.",
			},
		},
		"converge": {
			Summary: "Compara la implementación con spec, plan y tasks; lista brechas.",
			Steps: []string{
				"Relee criterios de aceptación, decisiones del plan y estado de las tasks.",
				"Inspecciona la implementación por criterio y anota evidencias.",
				"Lista brechas, divergencias y pruebas faltantes de forma explícita.",
				"Propón solo los follow-ups necesarios — no inventes alcance nuevo.",
			},
			Warnings: []string{
				"No des por hecha la feature sin evidencia frente a la spec.",
				"No amplíes el alcance en silencio durante la convergencia.",
			},
		},
	},
}

func lookupSkillBody(locale, step string) (skillTexts, skillBody) {
	locale = NormalizeLocale(locale)
	texts := skillLocales[locale]
	bodies := skillBodies[locale]
	if bodies == nil {
		texts = skillLocales["en"]
		bodies = skillBodies["en"]
	}
	body, ok := bodies[step]
	if !ok {
		body = skillBody{Summary: texts.defaultDesc}
	}
	return texts, body
}

func formatSDDFlow(currentStep string) string {
	parts := make([]string, 0, len(sddFlowSteps))
	current := strings.TrimPrefix(currentStep, "gospecify-")
	for _, step := range sddFlowSteps {
		if step == current {
			parts = append(parts, fmt.Sprintf("**%s**", step))
		} else {
			parts = append(parts, step)
		}
	}
	return strings.Join(parts, " → ")
}

func formatBulletList(items []string) string {
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	for i, item := range items {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%d. %s", i+1, item)
	}
	return b.String()
}

func formatWarningList(items []string) string {
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	for i, item := range items {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "- %s", item)
	}
	return b.String()
}
