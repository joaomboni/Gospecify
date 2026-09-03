# Tasks — Feature: Idioma

> Tarefas atômicas derivadas do plan.md. Executar em ordem; marcar `[x]` ao concluir.

---

## Fase A — Infraestrutura i18n

- [x] **T1** — Criar `internal/i18n/locales/en.json`, `es.json`, `pt.json` com chaves iniciais
- [x] **T2** — Implementar `go:embed locales/*.json`
- [x] **T3** — Implementar `T(key, args...)`, `SetLocale(code)`, fallback para `en`
- [x] **T4** — Implementar `NormalizeCode` (`en`, `es`, `pt`, `pt-BR` → `pt`)
- [x] **T5** — Testes unitários: T(), fallback, NormalizeCode, paridade de keys

---

## Fase B — Config global do usuário

- [x] **T6** — `ConfigFilePath()` via `os.UserConfigDir()/gospecify/config.toml` + `GOSPECIFY_CONFIG_DIR`
- [x] **T7** — `UserConfig { Lang }`, Load/Save TOML
- [x] **T8** — `SetConfigDirForTests` para testes
- [x] **T9** — Testes: save/load roundtrip, missing file

---

## Fase C — Resolução de idioma na CLI

- [x] **T10** — Flag persistente `--lang` em `root.go`
- [x] **T11** — `ResolveLang(flag, config)` em `resolve.go`
- [x] **T12** — `PersistentPreRunE`: resolver idioma e `SetLocale`
- [x] **T13** — Teste: `--lang pt` tem prioridade sobre config

---

## Fase D — Subcomando `lang`

- [x] **T14** — `gospecify lang set <code>`
- [x] **T15** — `gospecify lang show` (idioma + origem)
- [x] **T16** — Testes integração: lang set/show, invalid code

---

## Fase E — Migrar mensagens existentes

- [x] **T17** — Migrar `printSuccess` e prompt survey em `init.go`
- [x] **T18** — Migrar UsageError e erros de init
- [x] **T19** — Migrar `unknown integration` na borda CLI
- [x] **T20** — Migrar erros de validação de slug na borda CLI
- [x] **T21** — Prefixo `error:` localizado em `main.go`
- [x] **T22** — Teste paridade keys en ⊆ es/pt

---

## Fase F — Testes de integração e regressão

- [x] **T23** — Teste: `--lang pt init` stdout em português
- [x] **T24** — Teste: init en regressão happy path
- [x] **T25** — `go test ./...` passa

---

## Fase G — Documentação e release

- [x] **T26** — README: `--lang`, `lang set|show`, tabela en/es/pt
- [x] **T27** — CHANGELOG v0.2.0
- [x] **T28** — Constitution seção 6 atualizada
- [x] **T29** — Version bump `0.2.0`

---

## Fase H — Convergência

- [x] **T30** — CA-01 a CA-15 da spec.md atendidos
- [x] **T31** — tasks.md atualizado

---

## Estimativa

Implementado em v0.2.0.
