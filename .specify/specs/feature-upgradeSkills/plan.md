# Plan — feature-upgradeSkills

> Plano técnico para **GoSpecify**. Implementa a spec deste diretório.

---

## 1. Objetivo técnico

Implementar o subcomando `gospecify upgrade-skills` que, em projeto já inicializado, regenera **apenas** os arquivos de skill/comando gerenciados pela integração configurada, usando o conteúdo atual do CLI (`SkillContent` / `CommandContent`), sem tocar em `constitution.md`, `config.toml` (além do necessário para ler metadados) nem em `.specify/specs/**`.

---

## 2. Estado atual

- `gospecify init` gera skills/comandos via `writeIntegrationFiles()` em `internal/scaffold/writer.go`, usando `SkillContent` (LayoutSkills + frontmatter) ou `CommandContent` (generic).
- Projetos existentes guardam a integração em `.specify/config.toml` (`default_integration`, `project_name`), lidos por `domain.LoadProjectConfig`.
- `domain.FindProjectRoot` e o fluxo de `create-feat` já resolvem “estou dentro de um projeto GoSpecify?”.
- Não existe comando de upgrade: `init --force` reescreve o scaffold completo (incluindo artefatos SDD), o que viola CA-03/CA-04.
- `managed.json` é atualizado no `init` e no `create-feat` via hashes; o upgrade deve manter coerência só para os paths de skill/comando.

---

## 3. Stack e camadas

| Camada | Escolha | Motivo |
|---|---|---|
| CLI | cobra em `internal/cli/` | Mesmo padrão de `create-feat` |
| Domínio | `FindProjectRoot`, `LoadProjectConfig`, `IntegrationByKey`, `SkillNames` | Reuso sem nova abstração |
| Scaffold | nova `RunUpgradeSkills` + reuso de `SkillContent` / `CommandContent` / `updateManagedManifest` | Mesma fonte de conteúdo do `init` (RN-04) |
| i18n | chaves `upgrade_skills.*` + erros existentes | Constitution §6 |

---

## 4. Arquitetura

```
cmd/gospecify
  └── internal/cli/upgrade_skills.go
        └── domain.FindProjectRoot
        └── domain.LoadProjectConfig
        └── domain.IntegrationByKey(cfg.DefaultIntegration)
        └── scaffold.RunUpgradeSkills
              └── para cada step em SkillNames():
                    LayoutSkills  → SkillContent  → <SkillsRoot>/gospecify-<step>/SKILL.md
                    LayoutCommands → CommandContent → <SkillsRoot>/gospecify-<step>.md
              └── updateManagedManifest (somente paths reescritos)
```

### Fluxo

1. Resolver `projectRoot` a partir do CWD (`FindProjectRoot`); se falhar → erro i18n `error.not_gospecify_project` (CA-07).
2. Ler `project_name` e `default_integration` de `.specify/config.toml`.
3. Resolver integração via `IntegrationByKey`; se inválida/ausente → erro explícito.
4. Locale = `i18n.ActiveLocale()` (flag `--lang` / `lang set` / default `en`), alinhado ao `create-feat`. O `config.toml` atual **não** persiste locale de projeto.
5. Se `--dry-run`: listar paths relativos que seriam escritos; **não** gravar nada.
6. Caso contrário: regenerar e sobrescrever **somente** os arquivos gerenciados `gospecify-*` da integração; atualizar hashes desses paths em `managed.json`.
7. Imprimir resumo: integração, locale, lista de arquivos atualizados (CA-08).

### O que explicitamente não fazer

- Não chamar `RunInit` / `copyTree` / `init --force`.
- Não escrever em `.specify/constitution.md` nem em `.specify/specs/**`.
- Não criar skills fora do conjunto `domain.SkillNames()` (RN-06).
- Não alterar `default_integration` no `config.toml` nesta feature.

---

## 5. Flags e UX

| Flag | Descrição |
|---|---|
| `--dry-run` | Lista os arquivos que seriam atualizados; nenhuma escrita |
| _(global)_ `--lang` | Define o idioma do conteúdo regenerado e das mensagens |

**Sobrescrita:** na v1 o comando **sempre** reescreve os arquivos gerenciados `gospecify-*` (comportamento documentado no README). Não há merge com edições manuais. `--dry-run` é a salvaguarda para inspecionar o impacto antes do commit.

Não haverá prompt interativo obrigatório na v1 (adequado a CI e scripts).

---

## 6. Arquivos afetados

| Arquivo | Papel |
|---|---|
| `internal/cli/upgrade_skills.go` | Novo comando cobra |
| `internal/cli/root.go` | Registrar `upgrade-skills` |
| `internal/domain/` (se necessário) | Opções tipadas `UpgradeSkillsOptions` (ou struct mínima no scaffold) |
| `internal/scaffold/upgrade.go` (novo) ou extensão de `writer.go` / `feature.go` | `RunUpgradeSkills` |
| `internal/scaffold/writer.go` | Extrair/reusar lógica de destino de `writeIntegrationFiles` para um root de projeto existente |
| `internal/i18n/locales/{en,es,pt}.json` | Mensagens de sucesso/erro/`dry-run` |
| `internal/cli/cli_test.go` + testes scaffold | Cobertura do comando e invariantes |
| `README.md` | Documentar comando, aviso de sobrescrita, `--dry-run` |
| `CHANGELOG.md` | Entrada em `[Unreleased]` |

---

## 7. Decisões técnicas

| Tema | Decisão |
|---|---|
| Nome do comando | `upgrade-skills` (canônico na spec) |
| Fonte da integração | `default_integration` em `.specify/config.toml` |
| Fonte do locale | `i18n.ActiveLocale()` (não inventar campo novo no config nesta feature) |
| Conteúdo gerado | Reutilizar `SkillContent` / `CommandContent` — mesma saída do `init` atual |
| Escopo de escrita | Apenas paths sob `Integration.SkillsRoot` para steps de `SkillNames()` |
| Skills customizadas | Ignoradas (não listadas em `SkillNames()`) |
| `managed.json` | Atualizar hashes só dos arquivos reescritos |
| Dry-run | Sim, na v1 |
| Confirm / `--force` | Não na v1; documentar sobrescrita + `--dry-run` |
| Atualizar `cli_version` no config | Fora de escopo (spec: não “reparar” config completo) |

---

## 8. Estratégia de testes

### Unit / scaffold

- `RunUpgradeSkills` em projeto temp com `cursor-agent`: `SKILL.md` passa a ter frontmatter; `constitution.md` e `specs/.../spec.md` inalterados (hash/conteúdo).
- Mesmo fluxo com `generic`: atualiza `.specify/commands/gospecify-*.md` sem criar `SKILL.md`.
- `--dry-run`: nenhum arquivo muda; saída lista paths esperados.
- Projeto sem `.specify/`: erro; filesystem intacto.

### Integração CLI

- `init` (cursor-agent) → corromper/simplificar um `SKILL.md` antigo → `upgrade-skills` → frontmatter + corpo atuais.
- Garantir que paths sob `.specify/specs/` não entram no diff do upgrade.

### Regressão

- `create-feat` e `init` continuam verdes.

---

## 9. Riscos técnicos

| Risco | Mitigação |
|---|---|
| Sobrescrever skill editada à mão | README + `--help` + `--dry-run`; escopo só `gospecify-*` |
| Locale “errado” vs expectativa do time | Documentar que vale `--lang` / `lang set`; não ler locale inexistente no config |
| Falha no meio da lista de arquivos | Escrever arquivo a arquivo com erro explícito; v1 aceita parcial apenas se I/O falhar no meio (mensagem clara) — preferir validar integração/root antes de escrever |
| Duplicar lógica de paths do `init` | Extrair helper compartilhado de destino (skills vs commands) usado por `writeIntegrationFiles` e pelo upgrade |

---

## 10. Critério de pronto

A feature está pronta quando `gospecify upgrade-skills` em um projeto brownfield atualiza somente skills/comandos gerenciados para o formato atual do CLI (ex.: frontmatter YAML), preserva constitution e specs, cobre testes automatizados (incluindo dry-run e generic) e está documentada no README + CHANGELOG.

---

*Plano alinhado à spec. Próximo passo: `tasks.md`.*
