# Tarefas — feature-skillsRicas

> Tarefas atômicas derivadas de `plan.md`.

---

## Phase 1 — Modelo e render

- [x] **T1** — Definir struct de conteúdo por fase (`summary`, `steps`, `warnings`) e ampliar rótulos em `skillLocales` (Steps, Warnings, Flow, Paths, etc.) em `en` / `pt` / `es`
- [x] **T2** — Extrair/organizar catálogo em `internal/scaffold/skill_content.go` (ou equivalente) com entradas para as 6 fases × 3 idiomas, com paridade de detalhe
- [x] **T3** — Redigir conteúdo editorial mínimo por fase conforme o plan (`constitution`, `specify`, `plan`, `tasks`, `implement`, `converge`)
- [x] **T4** — Atualizar `skillDocument` para montar o corpo na ordem: título → projeto → instrução → passos → avisos → fluxo SDD (fase atual destacada) → caminhos dos artefatos
- [x] **T5** — Manter frontmatter com `name` estável e `description` = `summary` curto (`yamlQuoted`); LayoutCommands sem frontmatter
- [x] **T6** — Remover/substituir o mapa legado `skillCommands` de uma linha, evitando duplicação com o novo catálogo

## Phase 2 — Compatibilidade e regressão de geração

- [x] **T7** — Confirmar que `init` (LayoutSkills) grava `SKILL.md` já com conteúdo rico e frontmatter válido
- [x] **T8** — Confirmar que `init` / upgrade com `generic` grava comandos markdown ricos sem `SKILL.md` / sem frontmatter
- [x] **T9** — Confirmar que `upgrade-skills` propaga o corpo novo sem alterar `constitution.md` nem `.specify/specs/**`
- [x] **T10** — Garantir fallback para inglês quando o locale for desconhecido

## Phase 3 — Testes

- [x] **T11** — Testes unitários: cada fase em `pt` (ou table-driven) contém seções de passos e avisos
- [x] **T12** — Teste: `specify` inclui aviso explícito contra tech/stack; `implement` inclui aviso de uma task por vez
- [x] **T13** — Teste: frontmatter presente em `SkillContent` e ausente em `CommandContent`; `description` curta (não é o corpo inteiro)
- [x] **T14** — Teste: locale desconhecido cai no conteúdo inglês rico
- [x] **T15** — Teste de integração/scaffold: `RunInit` ou `RunUpgradeSkills` produz skill rica; SDD do projeto intacto no upgrade
- [x] **T16** — Rodar `go test ./...` e ajustar asserts antigos que dependiam só da frase curta legada

## Phase 4 — Documentação

- [x] **T17** — Atualizar `README.md` (skills mais orientativas; brownfield via `upgrade-skills`)
- [x] **T18** — Registrar a melhoria em `CHANGELOG.md` sob `[Unreleased]`
- [x] **T19** — Marcar M03 como concluído em `BACKLOG-melhorias.md`

---

*Executar uma tarefa por vez, validando testes antes de avançar.*
