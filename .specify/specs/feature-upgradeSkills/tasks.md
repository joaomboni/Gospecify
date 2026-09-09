# Tarefas — feature-upgradeSkills

> Tarefas atômicas derivadas de `plan.md`.

---

## Phase 1 — Domínio e scaffold

- [x] **T1** — Definir opções tipadas (`UpgradeSkillsOptions`: project root, integration, locale, dry-run, project name) em `internal/domain` ou no pacote scaffold
- [x] **T2** — Extrair helper compartilhado de paths de destino (LayoutSkills → `…/gospecify-<step>/SKILL.md`; LayoutCommands → `…/gospecify-<step>.md`) reutilizável por `writeIntegrationFiles` e pelo upgrade
- [x] **T3** — Implementar `scaffold.RunUpgradeSkills`: regenerar conteúdo com `SkillContent` / `CommandContent` apenas para `domain.SkillNames()`
- [x] **T4** — Em modo normal, sobrescrever só esses arquivos e atualizar hashes em `managed.json` via `updateManagedManifest`
- [x] **T5** — Em `--dry-run`, retornar/listar paths relativos sem gravar nada no disco
- [x] **T6** — Garantir que `RunUpgradeSkills` **não** escreve em `constitution.md`, `config.toml` nem `.specify/specs/**`

## Phase 2 — CLI e i18n

- [x] **T7** — Criar `internal/cli/upgrade_skills.go` com comando `upgrade-skills` e flag `--dry-run`
- [x] **T8** — Registrar o comando em `internal/cli/root.go`
- [x] **T9** — Resolver projeto (`FindProjectRoot`), config (`LoadProjectConfig`) e integração (`IntegrationByKey`); falhar com erro claro se não for projeto GoSpecify ou integração inválida
- [x] **T10** — Usar `i18n.ActiveLocale()` para conteúdo e mensagens
- [x] **T11** — Adicionar chaves i18n `upgrade_skills.*` em `en` / `es` / `pt` (sucesso, dry-run, erros)

## Phase 3 — Testes

- [x] **T12** — Teste scaffold: upgrade em projeto `cursor-agent` regenera `SKILL.md` com frontmatter e preserva `constitution.md` + `specs/**`
- [x] **T13** — Teste scaffold: upgrade com `generic` atualiza `.specify/commands/gospecify-*.md` sem criar `SKILL.md`
- [x] **T14** — Teste scaffold/CLI: `--dry-run` não altera arquivos e lista paths esperados
- [x] **T15** — Teste CLI: comando fora de projeto GoSpecify falha sem escrever arquivos
- [x] **T16** — Teste CLI de integração: `init` → skill “antiga” → `upgrade-skills` → formato atual; specs intactas
- [x] **T17** — Rodar `go test ./...` e garantir regressão zero em `init` / `create-feat`

## Phase 4 — Documentação

- [x] **T18** — Atualizar `README.md` (tabela de comandos, uso, aviso de sobrescrita, `--dry-run`)
- [x] **T19** — Registrar a feature em `CHANGELOG.md` sob `[Unreleased]`
- [x] **T20** — Marcar M02 como concluído em `BACKLOG-melhorias.md` após merge da implementação

---

*Executar uma tarefa por vez, validando testes antes de avançar.*
