# Changelog

Todas as alterações relevantes deste projeto são documentadas neste arquivo.

O formato segue [Keep a Changelog](https://keepachangelog.com/pt-BR/1.0.0/),
e o versionamento segue [Semantic Versioning](https://semver.org/lang/pt-BR/).

---

## [Unreleased]

### Changed

- `gospecify upgrade-skills` não sobrescreve mais arquivos editados ou sem hash em `managed.json`: eles são pulados e listados. Use `--force` para o comportamento anterior
- Skills pedem esclarecimento de ambiguidades, critérios numerados (`CA-01`), tarefas ligadas a critérios, testes executados antes do `[x]` e registro em `CONVERGENCE.md`; `plan`, `tasks` e `implement` param se o artefato anterior não estiver preenchido
- Templates de constitution, spec e tasks alinhados a essas regras

### Added

- Flag `upgrade-skills --force`
- Proteção de caminhos na integração `cursor-agent`: `.cursor/hooks.json`, `.cursor/hooks/gospecify-guard.sh`, `.specify/protected-paths` e o comando `gospecify guard`. Sem caminhos listados, nada é bloqueado; comandos de terminal não são cobertos
- Rule `.cursor/rules/gospecify.mdc` na integração `cursor-agent`, que orienta o agente a ler a constitution
- Skills/comandos gerenciados com conteúdo mais rico por fase: passos, avisos anti-padrão e referência ao fluxo SDD (`en` / `pt` / `es`)
- Comando `gospecify upgrade-skills` — regenera skills/comandos gerenciados em projeto já inicializado, sem alterar constitution nem specs
- Flag `upgrade-skills --dry-run` para pré-visualizar arquivos que seriam sobrescritos
- Skills geradas para Cursor, Copilot e Claude (`SKILL.md`) passam a incluir frontmatter YAML com `name` e `description`
- Comando `gospecify create-feat` — adiciona scaffold SDD (`spec.md`, `plan.md`, `tasks.md`) para nova feature em projeto existente
- Prompt interativo de nome da feature; flag `--feature` / `-f` para modo não-interativo
- Normalização automática para slug `feature-<nome>` (minúsculas, hífens)
- Prompt interativo de idioma no `gospecify init` (antes da seleção de integração)
- Templates gerados pelo `init` (constitution, spec, plan, tasks e skills) respeitam o idioma ativo (`en`, `es`, `pt`)

### Fixed

- Template `tasks.md` em inglês gerava o conteúdo do `plan.md`
- Testes de integração da CLI eram pulados em silêncio por um caminho de build incorreto
- Selecionar português ou espanhol no `init` não deixava mais os arquivos `.specify/` em inglês

### Added

- Documento `BACKLOG-melhorias.md` — lista priorizada de evoluções (uma por vez)

### Planned

- Publicar releases com binários pré-compilados
- Comando `gospecify converge` (validação spec ↔ código)

---

## [0.2.0] — 2026-09-01

### Added

- Suporte a idiomas da CLI: **inglês**, **espanhol**, **português**
- Flag global `--lang <code>` (en, es, pt)
- Subcomandos `gospecify lang set` e `gospecify lang show`
- Config global do usuário em `{UserConfigDir}/gospecify/config.toml`
- Pacotes `internal/i18n` e `internal/config`
- Testes i18n e integração CLI por idioma

---

## [0.1.0] — 2026-09-01

### Added

- MVP CLI: `gospecify init`, `gospecify integration list`
- Código Go: `cmd/gospecify`, `internal/cli`, `internal/domain`, `internal/scaffold`
- Templates embutidos (`go:embed`) para constitution, spec, plan, tasks e skills `gospecify-*`
- Integrações: cursor-agent, copilot, claude, generic
- Testes unitários e de integração CLI
- CI GitHub Actions (test, build, lint, release matrix)
- Estrutura SDD em `.specify/`, guia `SDD-essencia.md`, política de documentação
- `.gitignore`, `.golangci.yml`

### Changed

- Linguagem do projeto alterada de Rust para Go
- Nome oficial: **GoSpecify** (CLI: `gospecify`)

---

## Como registrar alterações

Ao fazer qualquer mudança relevante, adicione uma entrada em **`[Unreleased]`**:

```markdown
### Added
- Descrição do que foi adicionado (visão do usuário)

### Changed
- O que mudou e impacto para quem usa o CLI

### Fixed
- Bug corrigido
```

**Regra:** se afeta o usuário, entra no CHANGELOG **e** no README.md.

[Unreleased]: https://github.com/gospecify/gospecify/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/gospecify/gospecify/releases/tag/v0.2.0
[0.1.0]: https://github.com/gospecify/gospecify/releases/tag/v0.1.0
