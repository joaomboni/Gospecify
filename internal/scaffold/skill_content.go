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
				"Ask the user about anything ambiguous before writing; do not fill gaps with assumptions.",
				"Write the problem, user stories, acceptance criteria, and out of scope.",
				"Number the acceptance criteria (CA-01, CA-02, ...) and keep them testable and free of stack or implementation choices.",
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
				"Read the feature spec.md and constitution before proposing tech. If spec.md is missing or still the generated scaffold, stop and tell the user.",
				"Describe stack, architecture, affected files, and how the plan implements each acceptance criterion.",
				"Note technical risks.",
				"Write a Test strategy section: what is unit or integration tested and the command to run. Use a manual script only when automation is not viable, and justify it.",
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
				"Read spec.md and plan.md and derive small tasks that map to the plan sections. If either is missing or still the generated scaffold, stop and tell the user.",
				"Reference the acceptance criteria each task covers (e.g. CA-01) and check that every criterion has at least one task.",
				"Make each task checkable (one clear outcome).",
				"Order tasks so the project stays buildable as work progresses.",
				"In every phase that changes code, include writing and running the tests. For bug fixes, include a test that fails before the fix and passes after it.",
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
				"Read spec.md, plan.md, and tasks.md. If any is missing or still the generated scaffold, stop and tell the user.",
				"Pick exactly one unchecked task from tasks.md.",
				"Follow constitution and the feature plan while implementing that task only.",
				"For code tasks, write the test in the same step and run the relevant suite; follow the constitution's testing rules.",
				"Mark the task `[x]` only after the suite passes (or the manual check justified in the plan was performed), then stop or take the next single task.",
			},
			Warnings: []string{
				"Do not implement multiple tasks in one pass.",
				"Do not ignore constitution or jump to unplanned work.",
				"Do not leave running the tests to the user or advance while the suite is failing.",
			},
		},
		"converge": {
			Summary: "Compare implementation against spec, plan, and tasks; list gaps.",
			Steps: []string{
				"Re-read spec acceptance criteria, plan decisions, and tasks status.",
				"Inspect the implementation for each criterion and note evidence.",
				"List gaps, mismatches, and missing tests explicitly.",
				"Record the result in .specify/specs/<feature>/CONVERGENCE.md: for each criterion, its status, evidence (file, test, or command run), and gap.",
				"Propose only the follow-ups needed to close gaps — do not invent new scope.",
			},
			Warnings: []string{
				"Do not mark the feature done without evidence against the spec; mark what was not checked as not verified.",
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
				"Pergunte ao usuário sobre o que estiver ambíguo antes de escrever; não preencha lacunas com suposições.",
				"Escreva problema, histórias de usuário, critérios de aceite e fora de escopo.",
				"Numere os critérios de aceite (CA-01, CA-02, ...) e mantenha-os testáveis e livres de stack ou decisões de implementação.",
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
				"Leia a spec.md da feature e a constitution antes de propor tech. Se a spec.md não existir ou ainda for o scaffold gerado, pare e avise o usuário.",
				"Descreva stack, arquitetura, arquivos afetados e como o plan cobre cada critério de aceite.",
				"Anote os riscos técnicos.",
				"Escreva a seção Estratégia de testes: o que é unitário ou integração e o comando a rodar. Use roteiro manual só quando a automação for inviável, e justifique.",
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
				"Leia spec.md e plan.md e derive tarefas pequenas alinhadas às seções do plan. Se um deles não existir ou ainda for o scaffold gerado, pare e avise o usuário.",
				"Cite em cada tarefa os critérios de aceite que ela atende (ex.: CA-01) e confira se todo critério tem ao menos uma tarefa.",
				"Torne cada tarefa checável (um resultado claro).",
				"Ordene as tarefas para o projeto permanecer construível ao avançar.",
				"Em toda fase que altere código, inclua escrever e executar os testes. Em correção de bug, inclua um teste que falha antes e passa depois.",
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
				"Leia spec.md, plan.md e tasks.md. Se algum não existir ou ainda for o scaffold gerado, pare e avise o usuário.",
				"Escolha exatamente uma task não marcada em tasks.md.",
				"Siga a constitution e o plan da feature ao implementar só essa task.",
				"Em tarefa de código, escreva o teste no mesmo passo e execute a suíte relevante; siga as regras de testes da constitution.",
				"Marque a task com `[x]` só depois da suíte verde (ou da verificação manual justificada no plan ter sido executada) e pare, ou pegue a próxima única task.",
			},
			Warnings: []string{
				"Não implemente várias tasks de uma vez.",
				"Não ignore a constitution nem salte para trabalho não planejado.",
				"Não deixe a execução dos testes para o usuário nem avance com a suíte falhando.",
			},
		},
		"converge": {
			Summary: "Compare a implementação com spec, plan e tasks; liste lacunas.",
			Steps: []string{
				"Releia critérios de aceite, decisões do plan e status das tasks.",
				"Inspecione a implementação por critério e anote evidências.",
				"Liste lacunas, divergências e testes faltantes de forma explícita.",
				"Registre o resultado em .specify/specs/<feature>/CONVERGENCE.md: para cada critério, o status, a evidência (arquivo, teste ou comando executado) e a lacuna.",
				"Proponha só os follow-ups necessários — não invente escopo novo.",
			},
			Warnings: []string{
				"Não considere a feature pronta sem evidência contra a spec; marque como não verificado o que não foi checado.",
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
				"Pregunta al usuario sobre lo que sea ambiguo antes de escribir; no llenes vacíos con suposiciones.",
				"Escribe el problema, historias de usuario, criterios de aceptación y fuera de alcance.",
				"Numera los criterios de aceptación (CA-01, CA-02, ...) y mantenlos verificables y libres de stack o decisiones de implementación.",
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
				"Lee la spec.md de la feature y la constitution antes de proponer tech. Si spec.md no existe o sigue siendo el scaffold generado, detente y avisa al usuario.",
				"Describe stack, arquitectura, archivos afectados y cómo el plan cubre cada criterio.",
				"Anota los riesgos técnicos.",
				"Escribe la sección Estrategia de pruebas: qué es unitario o de integración y el comando a ejecutar. Usa un guion manual solo cuando la automatización sea inviable, y justifícalo.",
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
				"Lee spec.md y plan.md y deriva tareas pequeñas alineadas a las secciones del plan. Si alguno no existe o sigue siendo el scaffold generado, detente y avisa al usuario.",
				"Cita en cada tarea los criterios de aceptación que cubre (ej.: CA-01) y comprueba que todo criterio tenga al menos una tarea.",
				"Haz cada tarea verificable (un resultado claro).",
				"Ordena las tareas para que el proyecto siga siendo construible.",
				"En toda fase que cambie código, incluye escribir y ejecutar las pruebas. En correcciones de bugs, incluye una prueba que falle antes y pase después.",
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
				"Lee spec.md, plan.md y tasks.md. Si alguno no existe o sigue siendo el scaffold generado, detente y avisa al usuario.",
				"Elige exactamente una task sin marcar en tasks.md.",
				"Sigue la constitution y el plan de la feature al implementar solo esa task.",
				"En tareas de código, escribe la prueba en el mismo paso y ejecuta la suite relevante; sigue las reglas de pruebas de la constitution.",
				"Marca la task con `[x]` solo cuando la suite pase (o se haya realizado la verificación manual justificada en el plan) y detente, o toma la siguiente única task.",
			},
			Warnings: []string{
				"No implementes varias tasks de una vez.",
				"No ignores la constitution ni saltes a trabajo no planificado.",
				"No dejes la ejecución de las pruebas al usuario ni avances con la suite fallando.",
			},
		},
		"converge": {
			Summary: "Compara la implementación con spec, plan y tasks; lista brechas.",
			Steps: []string{
				"Relee criterios de aceptación, decisiones del plan y estado de las tasks.",
				"Inspecciona la implementación por criterio y anota evidencias.",
				"Lista brechas, divergencias y pruebas faltantes de forma explícita.",
				"Registra el resultado en .specify/specs/<feature>/CONVERGENCE.md: para cada criterio, el estado, la evidencia (archivo, prueba o comando ejecutado) y la brecha.",
				"Propón solo los follow-ups necesarios — no inventes alcance nuevo.",
			},
			Warnings: []string{
				"No des por hecha la feature sin evidencia frente a la spec; marca como no verificado lo que no se comprobó.",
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
