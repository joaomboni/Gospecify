# Tarefas — feature-frontmatterYaml

> Tarefas atômicas derivadas de `plan.md`.

---

## Phase 1 — Geração das skills

- [x] **T1** — Ajustar `internal/scaffold/renderer.go` para que `SkillContent()` gere frontmatter YAML no topo do `SKILL.md`
- [x] **T2** — Garantir que o frontmatter inclua `name` e `description` para cada etapa (`constitution`, `specify`, `plan`, `tasks`, `implement`, `converge`)
- [x] **T3** — Preservar o corpo Markdown atual da skill após o frontmatter, mantendo instrução principal e caminhos dos artefatos SDD

## Phase 2 — Idioma e compatibilidade

- [x] **T4** — Reutilizar os catálogos de idioma existentes (`en`, `pt`, `es`) para gerar `description` coerente no locale ativo
- [x] **T5** — Garantir fallback para inglês quando o locale for desconhecido
- [x] **T6** — Confirmar que a integração `generic` continua sem gerar `SKILL.md` e sem regressão funcional

## Phase 3 — Testes

- [x] **T7** — Adicionar/ajustar testes unitários para validar frontmatter YAML em `SkillContent()`
- [x] **T8** — Validar por teste que `name` corresponde ao identificador estável da skill (ex.: `gospecify-specify`)
- [x] **T9** — Validar por teste que a `description` muda conforme o idioma
- [x] **T10** — Adicionar/ajustar teste de integração para `init` com `cursor-agent`, verificando que o `SKILL.md` gerado contém frontmatter

## Phase 4 — Documentação

- [x] **T11** — Atualizar `README.md` se o formato das skills mudar de forma relevante para o usuário
- [x] **T12** — Registrar a melhoria em `CHANGELOG.md` sob `[Unreleased]`

---

*Executar uma tarefa por vez, validando testes antes de avançar.*
