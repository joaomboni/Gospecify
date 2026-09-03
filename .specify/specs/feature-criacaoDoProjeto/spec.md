# Feature: Criação do Projeto

> **Slug:** `feature-criacaoDoProjeto`  
> **Fase SDD:** Specify (o quê e por quê — sem decisões técnicas)  
> **Referência:** constitution em `.specify/constitution.md`

---

## 1. Contexto e problema

Desenvolvedores que usam assistentes de IA frequentemente começam projetos **sem estrutura**: prompts soltos, requisitos implícitos e código gerado sem rastreabilidade. Isso gera retrabalho, escopo inconsistente e dificuldade para retomar o trabalho dias depois.

O **GoSpecify** existe para introduzir o fluxo **Spec-Driven Development (SDD)** desde o primeiro comando — como CLI nativa, portável e independente de runtime externo.

**Esta feature** cobre apenas o **primeiro contato** do usuário com o GoSpecify: **criar/inicializar um projeto** já preparado para SDD, com assistente de IA escolhido e artefatos iniciais prontos para edição.

---

## 2. Personas

| Persona | Descrição | Necessidade principal |
|---|---|---|
| **Dev solo** | Desenvolve sozinho com Cursor/Claude/Copilot | Começar projeto novo com estrutura SDD em segundos |
| **Dev em time** | Compartilha repo com colegas | Estrutura padronizada (`.specify/`) versionável no Git |
| **Dev em CI/automação** | Scripts e pipelines | Inicializar projeto sem prompts interativos |

---

## 3. Objetivo da feature

Permitir que o usuário execute **um único comando** no terminal para:

1. Criar a **estrutura SDD** do projeto (pastas e arquivos base)
2. **Escolher** qual assistente de IA vai usar no dia a dia
3. Receber **artefatos iniciais** (constitution, spec, plan, tasks) prontos para preencher
4. Ter **integração instalada** no formato esperado pelo agente escolhido (ex.: skills no Cursor)

Ao final, o usuário deve saber **exatamente qual o próximo passo** no fluxo SDD (editar spec → plan → tasks → implementar).

---

## 4. User stories

### US-01 — Inicializar projeto novo

**Como** desenvolvedor,  
**quero** executar um comando no terminal para criar um projeto com estrutura SDD,  
**para** não precisar criar pastas e arquivos manualmente.

### US-02 — Inicializar diretório atual

**Como** desenvolvedor,  
**quero** inicializar o SDD no diretório onde já estou trabalhando,  
**para** adotar SDD em um repo existente sem mover arquivos.

### US-03 — Selecionar assistente de IA

**Como** desenvolvedor,  
**quero** escolher qual assistente de IA uso (Cursor, Copilot, Claude ou genérico),  
**para** receber arquivos de integração no formato correto para meu agente.

### US-04 — Artefatos SDD iniciais

**Como** desenvolvedor,  
**quero** que o projeto já contenha constitution, spec, plan e tasks iniciais,  
**para** começar a especificar minha primeira feature imediatamente.

### US-05 — Modo não-interativo

**Como** desenvolvedor ou pipeline de CI,  
**quero** inicializar um projeto passando todas as opções via flags,  
**para** automatizar a criação sem prompts no terminal.

### US-06 — Proteção contra sobrescrita acidental

**Como** desenvolvedor,  
**quero** ser avisado se o diretório alvo já contém arquivos do GoSpecify,  
**para** não perder customizações sem confirmar explicitamente.

### US-07 — Orientação pós-init

**Como** desenvolvedor iniciante em SDD,  
**quero** ver instruções claras após a inicialização,  
**para** saber o que fazer em seguida no fluxo SDD.

---

## 5. Critérios de aceite

> Cada item deve ser verificável (teste manual ou automatizado). A IA considera a feature **pronta** quando todos estiverem `[x]`.

### Estrutura gerada

- [ ] **CA-01** — Após init bem-sucedido, existe o diretório `.specify/` na raiz do projeto alvo
- [ ] **CA-02** — Existe `.specify/constitution.md` com conteúdo base (não vazio)
- [ ] **CA-03** — Existe `.specify/config.toml` registrando nome do projeto, integração escolhida e data de criação
- [ ] **CA-04** — Existe `.specify/specs/<feature-slug>/` com `spec.md`, `plan.md` e `tasks.md` (templates iniciais, não vazios)
- [ ] **CA-05** — O `<feature-slug>` default é `feature-inicial` ou valor informado pelo usuário via flag

### Integração com assistente de IA

- [ ] **CA-06** — Integrações disponíveis na v1: Cursor, GitHub Copilot, Claude Code, Generic
- [ ] **CA-07** — Ao escolher Cursor, arquivos de skill/comando SDD são instalados em `.cursor/skills/` (ou path equivalente documentado)
- [ ] **CA-08** — Ao escolher Copilot, arquivos são instalados em `.github/skills/` (ou path equivalente documentado)
- [ ] **CA-09** — Ao escolher Claude, arquivos são instalados em `.claude/skills/` (ou path equivalente documentado)
- [ ] **CA-10** — Ao escolher Generic, comandos markdown ficam em `.specify/commands/`
- [ ] **CA-11** — Skills/comandos cobrem o fluxo SDD mínimo: constitution, specify, plan, tasks, implement, converge

### Comportamento do comando

- [ ] **CA-12** — `gospecify init meu-projeto` cria subdiretório `meu-projeto/` com a estrutura SDD
- [ ] **CA-13** — `gospecify init --here` inicializa no diretório atual (cwd)
- [ ] **CA-14** — Modo interativo: se integração não informada, usuário seleciona em lista no terminal
- [ ] **CA-15** — Modo `--non-interactive`: exige `--integration`; falha com mensagem clara se ausente
- [ ] **CA-16** — Se diretório alvo já contém `.specify/` e `--force` não foi passado, comando falha sem alterar arquivos
- [ ] **CA-17** — Com `--force`, arquivos gerenciados pelo GoSpecify são atualizados; arquivos customizados pelo usuário são preservados quando possível
- [ ] **CA-18** — Nome de projeto inválido (vazio, path traversal, caracteres proibidos) é rejeitado com mensagem de erro compreensível

### Experiência do usuário

- [ ] **CA-19** — Em sucesso, terminal exibe resumo do que foi criado e **próximos passos SDD** (editar spec → plan → tasks)
- [ ] **CA-20** — Em falha, terminal exibe mensagem de erro acionável (sem stack trace exposto ao usuário final)
- [ ] **CA-21** — `--help` do comando `init` documenta todas as flags e exemplos de uso
- [ ] **CA-22** — Comando `gospecify integration list` lista integrações suportadas com nome legível

### Qualidade (referência constitution)

- [ ] **CA-23** — Comportamento idêntico em Linux, macOS, Windows e FreeBSD (salvo diferenças documentadas de permissão)
- [ ] **CA-24** — Init não requer conexão com internet
- [ ] **CA-25** — Init não executa código arbitrário — apenas gera/copia templates estáticos

---

## 6. Regras de negócio

| ID | Regra |
|---|---|
| **RN-01** | O CLI **scaffolda** artefatos; **não** preenche spec/plan/tasks com conteúdo de negócio do usuário |
| **RN-02** | A spec de uma feature **nunca** contém stack, frameworks ou linguagem — isso é responsabilidade do `plan.md` |
| **RN-03** | Integração escolhida no init é registrada em `.specify/config.toml` como default |
| **RN-04** | Slug de feature e nome de projeto aceitam apenas `[a-z0-9-]`, 1–64 caracteres |
| **RN-05** | Dados sensíveis do usuário não aparecem em logs ou stdout durante init |
| **RN-06** | Se init falhar no meio, o projeto alvo **não** fica em estado parcial corrompido |

---

## 7. Casos de borda

| Cenário | Comportamento esperado |
|---|---|
| Diretório alvo não existe | Criar diretório e prosseguir |
| Diretório alvo existe e está vazio | Prosseguir normalmente |
| Diretório alvo existe com arquivos não gerenciados pelo GoSpecify | Prosseguir; apenas adicionar `.specify/` e integração |
| Diretório alvo já tem `.specify/` | Falhar (ou exigir `--force`) |
| Usuário cancela seleção interativa (Ctrl+C) | Abortar sem criar/alterar arquivos |
| `--non-interactive` sem `--integration` | Falhar com mensagem: integração obrigatória |
| Nome `..` ou path absoluto como NAME | Rejeitar |
| Execução sem permissão de escrita | Falhar com mensagem clara |

---

## 8. Fora de escopo

Esta feature **não inclui**:

- Autenticação ou contas de usuário
- Compartilhamento/sync de specs entre usuários na nuvem
- Comandos `extension add`, `preset add`, `bundle install`
- Catálogo remoto de integrações ou templates
- Execução automática de implementação (`implement`) pelo CLI
- Validação/convergência automática spec ↔ código
- Mais de 4 integrações na v1
- Interface gráfica (GUI) ou TUI completa
- Instalador de sistema (deb/rpm/msi) — apenas binário/`go install`
- Tradução completa da CLI (i18n) — pode ser feature futura

---

## 9. Métricas de sucesso

| Métrica | Meta |
|---|---|
| Tempo para init interativo | < 30 segundos (excluindo input do usuário) |
| Arquivos gerados corretamente | 100% dos CA-01 a CA-05 |
| Init offline | Funciona sem rede |
| Taxa de falha silenciosa | 0% — todo erro exibe mensagem |

---

## 10. Definições

| Termo | Significado |
|---|---|
| **SDD** | Spec-Driven Development — desenvolvimento guiado por especificação |
| **Artefato SDD** | Arquivo markdown versionável: constitution, spec, plan, tasks |
| **Integração** | Conjunto de skills/comandos instalados para um assistente de IA específico |
| **Scaffold** | Estrutura inicial gerada automaticamente, pronta para edição humana |
| **Managed file** | Arquivo criado/atualizado pelo GoSpecify; pode ser sobrescrito com `--force` |

---

## 11. Perguntas em aberto (resolvidas)

- [x] **Q1** — Slug default da primeira feature: **`feature-inicial`** (flag `--feature` para override)
- [x] **Q2** — Idioma das mensagens da CLI na v1: **inglês** (default)
- [x] **Q3** — Init em repo Git existente cria commit automaticamente? **Não**

---

## 12. Handoff para plan e tasks

Após aprovação desta spec:

1. **plan.md** define *como* implementar (Go, pacotes, arquitetura, paths)
2. **tasks.md** decompõe em passos atômicos verificáveis
3. Implementação só começa quando CA-01 a CA-25 forem endereçados pelas tasks
