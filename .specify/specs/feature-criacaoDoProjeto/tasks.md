# Tasks — Feature: Criação do Projeto

> Tarefas atômicas derivadas do plan.md. Executar em ordem; marcar `[x]` ao concluir.

---

## Fase A — Bootstrap do repositório Go

- [x] **T1** — Inicializar módulo Go: `go mod init github.com/gospecify/gospecify`; criar `cmd/gospecify/main.go` mínimo
- [x] **T2** — Adicionar `.golangci.yml` e workflow GitHub Actions (`go test ./...`, `golangci-lint run`)
- [x] **T3** — Criar pacotes vazios: `internal/cli/`, `internal/domain/`, `internal/scaffold/`; `go build ./cmd/gospecify` compila sem erros

---

## Fase B — CLI skeleton

- [x] **T4** — Implementar `internal/cli/root.go` com cobra: binário `gospecify`, flags globais `--version`, `--verbose`
- [x] **T5** — Implementar subcomando stub `init` (parse de args: `NAME`, `--here`, `--force`, `--non-interactive`, `--integration`, `--feature`)
- [x] **T6** — Implementar subcomando stub `integration list` (lista hardcoded das 4 integrações v1)
- [x] **T7** — Teste em `internal/cli/cli_test.go`: executar binário via `os/exec`, `gospecify --help` e `gospecify init --help` exit code 0

---

## Fase C — Domínio e validação

- [x] **T8** — Criar `internal/domain/integration.go`: type `Integration` + constantes com métodos `Key()`, `DisplayName()`, `TargetDir()`
- [x] **T9** — Criar `internal/domain/project.go`: struct `InitOptions`; validação de slug
- [x] **T10** — Testes table-driven em `domain_test.go`

---

## Fase D — Templates

- [x] **T11** — Criar templates constitution, spec, plan, tasks
- [x] **T12** — Implementar `go:embed` e `renderer.go` com `text/template`
- [x] **T13** — Teste unitário: render de `spec.md.tmpl`

---

## Fase E — Integrações (skills)

- [x] **T14** — Skills SDD geradas programaticamente (constitution, specify, plan, tasks, implement, converge)
- [x] **T15** — Layout copilot e claude (mesmo conteúdo, paths distintos)
- [x] **T16** — Layout generic em `.specify/commands/`
- [x] **T17** — `writeIntegrationFiles` instala skills nos paths corretos

---

## Fase F — Scaffolding writer

- [x] **T18** — `writer.go`: criar diretórios `.specify/specs/<feature-slug>/`
- [x] **T19** — Escrita atômica via temp dir + copyTree
- [x] **T20** — Gerar `.specify/config.toml`
- [x] **T21** — Gerar `.specify/constitution.md` a partir de template
- [x] **T22** — Gerar spec/plan/tasks iniciais (default: `feature-inicial`)
- [x] **T23** — Merge/patch de `.gitignore`

---

## Fase G — Comando `init` completo

- [x] **T24** — Modo interativo com `survey` para seleção de integração
- [x] **T25** — Resolver target dir: `--here` / `NAME`
- [x] **T26** — Orquestração completa em `internal/cli/init.go`
- [x] **T27** — Modo `--non-interactive` exige `--integration`
- [x] **T28** — Mensagem de sucesso com próximos passos SDD

---

## Fase H — Testes de integração

- [x] **T29** — Teste init non-interactive + cursor-agent
- [x] **T30** — Teste init sem `--force` em dir existente falha
- [x] **T31** — Manifest `.specify/managed.json` com hashes
- [x] **T32** — Teste `integration list` imprime 4 integrações

---

## Fase I — Documentação e release prep

- [x] **T33** — README.md atualizado
- [x] **T34** — Requisitos de build e cross-compile documentados
- [x] **T35** — Job de release matrix em `.github/workflows/ci.yml`

---

## Fase J — Convergência (checklist final)

- [ ] **T36** — Rodar `go test ./...` — todos passam *(requer Go 1.22+ instalado)*
- [ ] **T37** — Rodar `golangci-lint run`
- [ ] **T38** — Executar manualmente `go run ./cmd/gospecify init ...`
- [x] **T39** — Artefatos alinhados com spec.md (CA-01 a CA-25)
- [x] **T40** — tasks.md e CHANGELOG.md atualizados

---

## Dependências entre fases

```
A → B → C → D → E → F → G → H → I → J
```

## Estimativa

MVP implementado em v0.1.0.
