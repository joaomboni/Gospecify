# Plano — feature-continuaProjeto

> Plano técnico para **GoSpecify**. Implementa a spec deste diretório.

---

## 1. Objetivo técnico

Implementar subcomando `gospecify create-feat` que adiciona scaffold SDD de uma nova feature em projeto existente.

---

## 2. Stack

| Camada | Escolha | Motivo |
|---|---|---|
| CLI | cobra + survey | Consistente com `init` |
| Domínio | `internal/domain/feature.go` | Slug, FindProjectRoot, LoadProjectConfig |
| Scaffold | `internal/scaffold/feature.go` | Reutiliza templates localizados existentes |
| i18n | chaves `create_feat.*` | Mensagens e prompts traduzidos |

---

## 3. Arquitetura

```
cmd/gospecify
  └── internal/cli/create_feat.go     # comando + prompt
        └── domain.FindProjectRoot
        └── domain.BuildFeatureSlug
        └── scaffold.RunCreateFeature
              └── writeFeatureArtifacts (spec/plan/tasks)
              └── updateManagedManifest
```

### Fluxo

1. Resolver `projectRoot` (walk up até `.specify/`)
2. Obter nome da feature (prompt ou `--feature`)
3. `BuildFeatureSlug` → `feature-<slug>`
4. Gerar 3 arquivos markdown com `RenderTemplate(locale)`
5. Atualizar hashes em `managed.json`
6. Imprimir próximos passos SDD

### Flags

| Flag | Descrição |
|---|---|
| `--feature`, `-f` | Nome da feature (sem prefixo obrigatório) |
| `--non-interactive` | Sem prompt; exige `--feature` |
| `--force` | Sobrescreve arquivos se feature já existir |

---

## 4. Testes

- Unit: `BuildFeatureSlug`, `FindProjectRoot`
- Scaffold: `RunCreateFeature` cria arquivos PT; erro se duplicado
- Integração CLI: init + create-feat `--non-interactive --feature continuaProjeto`

---

*Plano alinhado à spec. Preencher tasks antes de implementar.*
