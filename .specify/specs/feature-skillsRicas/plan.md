# Plan — feature-skillsRicas

> Plano técnico para **GoSpecify**. Implementa a spec deste diretório.

---

## 1. Objetivo técnico

Enriquecer o corpo gerado por `SkillContent` / `CommandContent` (via `skillDocument`) com seções estruturadas por fase — **passo a passo**, **avisos** e **fluxo SDD** — em `en` / `pt` / `es`, sem alterar a API pública do CLI nem o frontmatter mínimo (`name` + `description` curta). A propagação para projetos existentes fica a cargo do `upgrade-skills` já existente (M02).

---

## 2. Estado atual

- Conteúdo das skills montado em `internal/scaffold/renderer.go`:
  - `skillCommands[locale][step]` → uma linha de instrução (também usada como `description` do frontmatter)
  - `skillLocales` → rótulos de seção (`Instruction`, `Project`, `SDD artifact paths`)
  - `skillDocument` monta título + projeto + instrução + lista fixa de paths
- `init` e `upgrade-skills` já consomem `SkillContent` / `CommandContent`; **nenhum comando novo** é necessário para propagar o texto rico.
- Frontmatter YAML (M01) e upgrade brownfield (M02) estão prontos.

Gap: o corpo não tem passos, avisos nem mapa do fluxo — só a instrução curta.

---

## 3. Estratégia

### 3.1 Modelo de conteúdo por fase

Expandir o catálogo textual para cada `step` ∈ `SkillNames()` e cada locale, com campos:

| Campo | Uso |
|---|---|
| `summary` | Instrução principal (1 frase); alimenta o corpo **e** o `description` do frontmatter (permanece curto) |
| `steps` | Lista ordenada de ações desta fase (3–6 itens) |
| `warnings` | Anti-padrões explícitos da fase (2–4 itens) |
| `reads` / `writes` (opcional no texto) | Artefatos a consultar / gravar — pode aparecer nas seções de passos e paths |

Manter rótulos de seção localizados (ex.: `Steps`, `Warnings`, `SDD flow`) em `skillLocales` (ou struct ampliada).

### 3.2 Estrutura do Markdown gerado

Ordem sugerida do corpo (após frontmatter, se LayoutSkills):

1. `# gospecify-<step>`
2. Projeto: `<projectName>`
3. **Instrução** — `summary`
4. **Passos** — lista numerada / bullets de `steps`
5. **Avisos** — bullets de `warnings`
6. **Fluxo SDD** — linha fixa da cadeia de fases, destacando a fase atual
7. **Caminhos dos artefatos** — paths `.specify/…` (como hoje, eventualmente afinados por fase)

Limite de tamanho (CA-09 / RN-07): alvo ~40–80 linhas por skill; não embutir `SDD-essencia.md`.

### 3.3 Conteúdo editorial mínimo por fase (orientação)

| Fase | Ênfase dos passos | Avisos-chave |
|---|---|---|
| `constitution` | Ler contexto do projeto; gravar princípios estáveis | Não misturar detalhes de uma feature pontual |
| `specify` | Problema, US, CA, fora de escopo | **Sem stack/tech**; não pular para plan/código |
| `plan` | Stack, arquitetura, alinhamento à spec | Não reabrir escopo da spec sem acordo; não implementar ainda |
| `tasks` | Quebrar plan em tarefas atômicas verificáveis | Não fundir implement com tasks; uma responsabilidade por task |
| `implement` | Executar **uma** task; validar; marcar | Não pular tasks; respeitar constitution |
| `converge` | Diff intenção × código; listar lacunas | Não “passar” sem evidência; não inventar escopo novo |

Textos finais em `en` / `pt` / `es` com **paridade** (mesmo nível de detalhe nos três idiomas).

### 3.4 Frontmatter

- `name`: inalterado (`NormalizeSkillDirName`)
- `description`: continua sendo o `summary` curto (não o corpo inteiro)
- Escaping YAML existente (`yamlQuoted`) permanece

### 3.5 Propagação

- `init` → automaticamente rico (mesma função de render)
- Projetos antigos → `gospecify upgrade-skills` (sem mudanças de comando nesta feature)
- Documentar no README/CHANGELOG que o conteúdo das skills foi enriquecido e que brownfield usa `upgrade-skills`

---

## 4. Arquitetura

```
internal/scaffold/renderer.go
  skillLocales          → rótulos (Instruction, Steps, Warnings, Flow, Paths…)
  skillBodies[locale][step] → { summary, steps[], warnings[] }
  skillDocument(...)
        → frontmatter(summary) [opcional]
        → corpo estruturado

writeIntegrationFiles / RunUpgradeSkills
        → sem mudança de contrato (já chamam SkillContent/CommandContent)
```

### Opções de implementação (decisão)

| Opção | Prós | Contras |
|---|---|---|
| **A. Structs + maps em Go** (preferida na v1) | Simples, type-safe, já é o padrão atual | Arquivo `renderer.go` (ou `skill_content.go`) cresce |
| B. Templates `*.md.tmpl` por fase/locale embutidos | Edição editorial mais fácil | Mais arquivos; parsing; overkill para ~6 fases |

**Decisão v1:** opção **A** — extrair conteúdo para `internal/scaffold/skill_content.go` se `renderer.go` ficar grande demais; manter geração em `skillDocument`.

Não alterar `internal/cli/` além do necessário para docs/testes de regressão.

---

## 5. Arquivos afetados

| Arquivo | Papel |
|---|---|
| `internal/scaffold/renderer.go` e/ou `skill_content.go` | Modelo rico + montagem do Markdown |
| `internal/scaffold/scaffold_test.go` / testes dedicados | Validar seções, idiomas, frontmatter, fallback |
| `internal/scaffold/upgrade_test.go` (ajuste se asserts fracos) | Garantir que upgrade ainda regenera corpo novo |
| `README.md` | Nota breve sobre skills mais orientativas + `upgrade-skills` |
| `CHANGELOG.md` | Entrada em `[Unreleased]` |

Fora de escopo de alteração funcional: `upgrade_skills.go`, `create_feat.go`, templates de spec/plan/tasks do `init`.

---

## 6. Decisões técnicas

| Tema | Decisão |
|---|---|
| Onde vive o texto | Código Go (maps/structs), não cópia do `SDD-essencia.md` |
| `description` do frontmatter | Continua curta (`summary`); detalhe no corpo |
| Idiomas | Paridade `en` / `pt` / `es`; fallback `NormalizeLocale` → `en` |
| Layouts | Mesmo corpo para LayoutSkills e LayoutCommands; frontmatter só no primeiro |
| CLI novo | Nenhum |
| Tamanho | Preferir bullets curtos; evitar prosa longa |
| Destaque da fase no fluxo | Texto do fluxo com marcação da fase atual (ex.: negrito ou `→ **specify** →`) |

---

## 7. Estratégia de testes

### Unit

- `SkillContent("specify", …, "pt")` contém seções de passos e avisos em português e frontmatter válido
- `SkillContent("implement", …, "en")` contém aviso de “uma task por vez” (ou equivalente)
- Locale desconhecido → inglês
- `CommandContent` (generic) tem o corpo rico **sem** frontmatter
- `description` no frontmatter ≠ corpo inteiro (permanece uma linha/`summary`)

### Integração / regressão

- `init` cursor-agent: `SKILL.md` rico
- `upgrade-skills` regenera corpo rico sem alterar constitution/specs
- Suite existente de frontmatter e upgrade continua verde

---

## 8. Riscos técnicos

| Risco | Mitigação |
|---|---|
| Skill longa demais para o agente | Cap editorial; revisão CA-09 nos testes (presença de seções, não volume mínimo alto) |
| Drift entre idiomas | Checklist de paridade na tasks; mesmo número de steps/warnings por fase |
| Quebra de testes que buscam só a frase antiga | Atualizar asserts para novas seções; manter `summary` alinhado ao sentido anterior |
| Duplicar manual SDD | Skills = operacional curto; manuais permanecem em `docs/` |

---

## 9. Critério de pronto

A feature está pronta quando as seis skills/comandos gerados em `en`/`pt`/`es` incluem passos, avisos e fluxo SDD, preservam frontmatter curto nas integrações LayoutSkills, passam nos testes automatizados, e brownfield obtém o conteúdo via `upgrade-skills` sem `init --force`, com README/CHANGELOG atualizados.

---

*Plano alinhado à spec. Próximo passo: `tasks.md`.*
