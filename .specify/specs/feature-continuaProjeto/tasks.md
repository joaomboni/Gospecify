# Tarefas — feature-continuaProjeto

> Tarefas atômicas derivadas de plan.md.

---

## Phase 1 — Domínio

- [x] **T1** — `domain/feature.go`: `BuildFeatureSlug`, `FindProjectRoot`, `LoadProjectConfig`, `CreateFeatureOptions`
- [x] **T2** — Testes unitários `feature_test.go`

## Phase 2 — Scaffold

- [x] **T3** — `scaffold/feature.go`: `RunCreateFeature`, `writeFeatureArtifacts`, `updateManagedManifest`
- [x] **T4** — Testes scaffold `feature_test.go`

## Phase 3 — CLI e i18n

- [x] **T5** — `cli/create_feat.go` + registro em `root.go`
- [x] **T6** — Chaves i18n en/es/pt (`create_feat.*`, erros)
- [x] **T7** — Testes integração CLI (`TestCreateFeatNonInteractive`, `TestCreateFeatNotInProject`)

## Phase 4 — Documentação

- [x] **T8** — README (tabela de comandos + uso rápido)
- [x] **T9** — CHANGELOG `[Unreleased]`

---

*Feature implementada conforme tasks acima.*
