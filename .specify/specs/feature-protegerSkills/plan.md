# Plano — feature-protegerSkills

> Implementa a `spec.md` deste diretório.

---

## 1. Abordagem

| Parte | Arquivo | Decisão |
|---|---|---|
| Proteção | `internal/scaffold/upgrade.go` | Classifica cada arquivo como desatualizado, atual ou editado, comparando com o hash de `managed.json`, antes de gravar qualquer um |
| Rule | `internal/scaffold/rule_content.go`, `internal/domain/integration.go` | `Integration.RulePath`; vazio quando a integração não tem rule |
| Lista única | `integrationFiles` | `init` e `upgrade-skills` usam a mesma lista de arquivos gerenciados |
| Conteúdo | `internal/scaffold/skill_content.go`, `templates/locales/` | Regras citam a constitution sem número de seção, que varia entre projetos |
| CLI | `internal/cli/upgrade_skills.go`, `internal/i18n/locales/` | Flag `--force` e lista de pulados |

O hash de um arquivo pulado não é regravado; se fosse, a proteção sumiria na execução seguinte. Diferença só de CRLF não conta como edição.

---

## 2. Riscos

- Mudança de comportamento para quem dependia da sobrescrita: destacada no CHANGELOG.
- Skills editadas não recebem melhorias até o uso de `--force`: a saída avisa.

---

## 3. Estratégia de testes

- Unitários: `internal/scaffold/protect_test.go`
- Integração: `internal/cli/cli_test.go` (com e sem `--force`)
- Comando: `go test ./...`
