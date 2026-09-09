# Feature: Atualizar skills em projeto existente

> **Slug:** `feature-upgradeSkills`  
> **Fase SDD:** Specify (o quê e por quê — sem decisões técnicas)  
> **Referência:** constitution em `.specify/constitution.md` (seções 6, 8 e 10)  
> **Backlog:** M02

---

## 1. Contexto e problema

O GoSpecify evolui o conteúdo das skills ao longo do tempo (ex.: frontmatter YAML no M01; conteúdo mais rico no M03). Projetos já inicializados — como o `amil-service` — continuam com as skills geradas na época do `init`.

Hoje, trocar o binário da CLI **não** atualiza os arquivos de skill no repositório. A única alternativa automatizada próxima é `gospecify init --force`, que regenera o scaffold e **pode sobrescrever** `constitution.md` e artefatos em `.specify/specs/**` já preenchidos pelo time.

O resultado é atrito: ou o time edita skills à mão, ou corre risco de apagar trabalho ao forçar o `init`. Melhorias novas do CLI ficam presas a projetos novos e não chegam de forma segura aos projetos brownfield.

---

## 2. Objetivo

Permitir que, **dentro de um projeto já inicializado** (com `.specify/`), o usuário atualize **apenas** as skills ou comandos gerenciados pelo GoSpecify para a versão atual do CLI, sem recriar nem alterar a constitution nem as specs/plans/tasks existentes.

Comando esperado (nome canônico da v1):

```bash
gospecify upgrade-skills
```

---

## 3. Valor esperado

- Projetos existentes herdam melhorias de skill (frontmatter, textos futuros) sem `init --force`
- O time versiona skills atualizadas no Git com diff previsível e restrito
- Habilita o M03 (skills mais ricas): o conteúdo novo pode ser propagado depois via o mesmo comando

---

## 4. User stories

### US-01 — Atualizar skills sem tocar no SDD do projeto

**Como** mantenedor de um projeto já com `.specify/` e skills versionadas,  
**quero** um comando que reescreva só as skills/comandos gerenciados,  
**para** receber melhorias do CLI (ex.: frontmatter YAML) sem perder constitution nem specs.

### US-02 — Diff seguro para o time

**Como** membro do time que revisa PRs,  
**quero** que o upgrade altere apenas os arquivos de skill/comando conhecidos,  
**para** revisar e commitar a mudança com confiança.

### US-03 — Funcionar com a integração já configurada

**Como** usuário do projeto,  
**quero** que o comando use a integração já registrada no projeto,  
**para** não precisar informar de novo Cursor, Copilot, Claude ou generic.

### US-04 — Preparar terreno para skills mais ricas

**Como** mantenedor do GoSpecify,  
**quero** que o mesmo mecanismo sirva para propagar conteúdo futuro das skills,  
**para** não depender de upgrade manual em cada repositório cliente.

---

## 5. Critérios de aceite

- [x] **CA-01** — Existe o comando `gospecify upgrade-skills` utilizável em projeto com `.specify/`
- [x] **CA-02** — O comando atualiza apenas skills/comandos gerenciados pela integração instalada no projeto
- [x] **CA-03** — O comando **não** altera `constitution.md`
- [x] **CA-04** — O comando **não** altera arquivos em `.specify/specs/**` (spec, plan, tasks existentes)
- [x] **CA-05** — Após o upgrade, skills de integrações baseadas em `SKILL.md` refletem o formato atual do CLI (incluindo frontmatter YAML com `name` e `description`, quando aplicável)
- [x] **CA-06** — Para integração `generic`, o comando atualiza os comandos markdown em `.specify/commands/` sem criar `SKILL.md`
- [x] **CA-07** — Se o diretório atual não for um projeto GoSpecify (sem `.specify/`), o comando falha com mensagem clara e não altera arquivos
- [x] **CA-08** — O comando reporta sucesso de forma legível (quais arquivos foram atualizados ou confirmação equivalente)
- [x] **CA-09** — README e CHANGELOG documentam o novo comando
- [x] **CA-10** — O usuário não precisa reexecutar `init` nem usar `--force` no projeto inteiro para obter o benefício

---

## 6. Regras de negócio

| ID | Regra |
|---|---|
| **RN-01** | Upgrade de skills é operação restrita: só artefatos de skill/comando gerenciados |
| **RN-02** | Artefatos SDD do usuário (constitution e specs) são intocáveis por este comando |
| **RN-03** | A integração alvo vem da configuração do projeto já inicializado |
| **RN-04** | O conteúdo gerado deve ser o mesmo que o CLI atual produziria num `init` novo para essa integração e idioma aplicável |
| **RN-05** | Em caso de falha, não deixar o projeto num estado parcialmente corrompido de forma silenciosa; erros devem ser explícitos |
| **RN-06** | Skills customizadas pelo usuário fora do conjunto gerenciado pelo GoSpecify não são responsabilidade deste comando na v1 |
| **RN-07** | O comando deve ser seguro o bastante para uso em projetos brownfield reais (ex.: amil-service) |

---

## 7. Casos de borda

| Cenário | Comportamento esperado |
|---|---|
| Projeto com integração `cursor-agent` | Atualiza `SKILL.md` sob `.cursor/skills/gospecify-*` |
| Projeto com `copilot` / `claude` | Atualiza skills nos respectivos diretórios |
| Projeto com `generic` | Atualiza comandos em `.specify/commands/`, sem `SKILL.md` |
| Skills antigas sem frontmatter | Passam a ter o formato atual (com frontmatter, se for LayoutSkills) |
| Diretório sem `.specify/` | Erro claro; nenhuma escrita |
| Constitution e specs já editados | Permanecem intactos após o upgrade |
| Idioma do projeto / CLI | Skills regeneradas no idioma coerente com a configuração ativa (en/pt/es) |

---

## 8. Fora de escopo

- Sobrescrever ou “reparar” `constitution.md`, `config.toml` completo ou specs existentes
- `init --force` como substituto deste comando
- Upgrade automático silencioso ao abrir o projeto ou ao rodar outros comandos
- Migrar skills para `.agents/skills/` (item separado do backlog)
- Conteúdo mais rico das skills em si (M03 / `feature-skillsRicas`) — esta feature só **propaga** o que o CLI já sabe gerar
- Diff interativo / merge semântico arquivo a arquivo com o usuário
- Atualizar o binário da CLI nos ambientes dos colegas (isso é distribuição/release)

---

## 9. Riscos e dúvidas

- Skills que o time editou manualmente serão sobrescritas — a v1 deve deixar isso explícito na documentação (e, se fizer sentido no plan, via flag de confirmação/`--force` ou dry-run)
- Confirmar se o idioma deve vir só da flag/`lang` ativos ou também de metadados gravados no projeto
- Garantir que `managed.json` (se usado) continue coerente após o upgrade, sem expandir escopo além do necessário

---

## 10. Métrica de sucesso

Em um projeto brownfield com `.specify/` e skills antigas, após instalar o CLI novo e rodar `gospecify upgrade-skills`, as skills/comandos gerenciados refletem o formato atual (ex.: frontmatter YAML), enquanto constitution e specs do time permanecem inalteradas.
