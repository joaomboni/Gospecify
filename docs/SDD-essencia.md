# Spec-Driven Development (SDD) — A Essência do Princípio

> Manual sobre **o que é** e **por que funciona** o SDD — independente de ferramentas, frameworks ou agentes de IA.

---

## 1. A ideia central em uma frase

**Spec-Driven Development (SDD)** é uma forma de desenvolver software em que a **especificação de intenção** — o *o quê* e o *por quê* — vem **antes** e **guia** a implementação, em vez de ser um documento descartável ou um prompt solto para a IA.

A especificação deixa de ser "papelada" e passa a ser o **artefato principal** do trabalho.

---

## 2. O problema que o SDD resolve

### Desenvolvimento tradicional

Por décadas, o fluxo foi:

```
Ideia → (talvez um doc) → Código → Spec vira lixo
```

O código era rei. A especificação servia para alinhar equipes no início e depois era ignorada.

### "Vibe coding" com IA

Com agentes de IA, surgiu um novo anti-padrão:

```
Prompt vago → IA gera código → Refatoração caótica → Resultado imprevisível
```

Problemas comuns:

- A IA **decide sozinha** arquitetura, stack e escopo
- Requisitos ficam **implícitos** no código gerado
- Cada sessão de chat **recomeça do zero** — sem memória estruturada
- Difícil saber se o código **realmente atende** o que você queria
- Manutenção vira um labirinto sem mapa

### A resposta do SDD

```
Intenção clara → Spec refinada → Plano técnico → Tarefas → Implementação → Convergência
```

Você **não pede código de primeira**. Você constrói uma cadeia de artefatos que a IA (ou um humano) pode executar com precisão.

---

## 3. A inversão de papéis

| Papel tradicional | Papel no SDD |
|---|---|
| Código = produto final | **Spec = fonte da verdade** |
| Spec = guia temporária | Spec = **executável** (gera plano, tarefas, código) |
| Implementação primeiro | **Intenção primeiro** |
| Prompt único | **Refinamento em fases** |
| IA improvisa | IA **executa** sobre artefatos claros |

> **Especificações executáveis**: no SDD, a spec não descreve apenas *como deveria ser* — ela é estruturada de forma que possa ser **decomposta, validada e transformada** em implementação.

---

## 4. Os quatro pilares da essência

### Pilar 1 — Intenção antes de implementação

Separe sempre:

- **O quê** — funcionalidade, comportamento, regras de negócio
- **Por quê** — motivação, problema que resolve, valor para o usuário
- **Como** — stack, arquitetura, padrões técnicos

Erro clássico: misturar os três no mesmo prompt.  
No SDD: primeiro define *o quê/por quê*, **depois** decide *como*.

### Pilar 2 — Artefatos versionáveis, não conversas efêmeras

O SDD produz documentos **persistentes** no repositório:

| Artefato | Pergunta que responde |
|---|---|
| **Constitution** | Quais são as regras imutáveis do projeto? |
| **Spec** | O que vamos construir e por quê? |
| **Plan** | Como vamos construir tecnicamente? |
| **Tasks** | Quais passos atômicos executar? |

Esses artefatos vivem no Git. Qualquer pessoa (ou IA) pode retomar o trabalho a partir deles — não depende do histórico de um chat.

### Pilar 3 — Refinamento progressivo, não geração única

SDD **não é** "um prompt gigante → código pronto".

É um processo de **afunilamento**:

```
Ideia bruta
    ↓  (clarificar ambiguidades)
Spec com user stories e critérios de aceite
    ↓  (decidir stack e arquitetura)
Plano técnico
    ↓  (quebrar em passos verificáveis)
Lista de tarefas
    ↓  (executar uma de cada vez)
Código
    ↓  (comparar código vs spec)
Convergência — ou voltar e ajustar
```

Cada fase **valida** a anterior antes de avançar.

### Pilar 4 — Convergência explícita

No final, você pergunta:

> *"O que foi implementado corresponde ao que a spec promete?"*

Se não corresponde, você **não improvisa** — você atualiza spec, plano ou tarefas e executa de novo. Esse loop é intencional.

---

## 5. As fases do SDD (conceito puro)

### Fase 0 — Constitution (constituição do projeto)

**O que é:** princípios de governança que valem para *todo* o projeto.

**Exemplos de conteúdo:**

- Padrões de qualidade de código
- Política de testes (cobertura mínima, tipos de teste)
- Convenções de UX
- Requisitos de performance
- Regras de segurança

**Por que existe:** evita que cada feature reinvente as regras do jogo. A IA (e humanos) consultam isso antes de tomar decisões.

**Analogia:** a constituição de um país — difícil de mudar, orienta todas as leis.

---

### Fase 1 — Specify (especificação)

**O que é:** descrição do *o quê* e *por quê*, **sem** decisões técnicas.

**Deve conter:**

- Problema que resolve
- Personas / usuários afetados
- User stories (`Como [persona], quero [ação], para [benefício]`)
- Critérios de aceite (como saber que está pronto)
- Regras de negócio
- Casos de borda importantes
- O que **não** está no escopo (explicitamente)

**Não deve conter:**

- Linguagem de programação
- Frameworks
- Estrutura de banco de dados
- Detalhes de API

**Exemplo ruim (mistura o quê com o como):**

> "Criar endpoint REST em FastAPI com PostgreSQL para upload de fotos."

**Exemplo bom (só intenção):**

> "Usuários devem organizar fotos em álbuns agrupados por data. Álbuns podem ser reordenados por drag-and-drop. Fotos nunca ficam dentro de outros álbuns. Metadados das fotos devem ser persistidos localmente — nada é enviado para servidores externos."

---

### Fase 2 — Plan (plano técnico)

**O que é:** tradução da spec em decisões de *como* implementar.

**Deve conter:**

- Stack escolhida (e por quê)
- Arquitetura (camadas, módulos, serviços)
- Modelo de dados
- Contratos de API (se aplicável)
- Estratégia de testes
- Dependências externas
- Riscos técnicos

**Regra:** o plano **deve respeitar** a constitution e **implementar** a spec — não inventar funcionalidades novas.

---

### Fase 3 — Tasks (tarefas)

**O que é:** decomposição do plano em passos **atômicos e verificáveis**.

**Características de uma boa tarefa:**

- Pequena o suficiente para completar em uma sessão
- Tem critério claro de "feito"
- Pode ser executada independentemente (ou dependências explícitas)
- Verificável (teste, lint, revisão visual)

**Exemplo:**

```
[ ] Criar schema SQLite para álbuns (id, nome, data_criacao, ordem)
[ ] Criar schema SQLite para fotos (id, album_id, caminho, metadados_json)
[ ] Implementar listagem de álbuns ordenados por data
[ ] Implementar drag-and-drop para reordenar álbuns
[ ] Implementar grid de preview de fotos dentro de um álbum
[ ] Escrever testes para regras de negócio (foto não pode estar em álbum aninhado)
```

---

### Fase 4 — Implement (implementação)

**O que é:** executar as tarefas, uma a uma ou em lote, **seguindo o plano**.

**Regras:**

- Não pular tarefas
- Não expandir escopo sem atualizar a spec
- Commitar incrementalmente
- Rodar testes a cada tarefa concluída

Com IA: você entrega a spec + plano + tarefas como contexto e pede execução **tarefa por tarefa**, não "faça tudo de uma vez".

---

### Fase 5 — Converge (convergência)

**O que é:** verificação de que implementação, plano e spec estão alinhados.

**Perguntas de convergência:**

- Todos os critérios de aceite da spec foram atendidos?
- O plano técnico foi seguido?
- Todas as tarefas foram concluídas?
- Há funcionalidade implementada que **não** está na spec? (scope creep)
- Há requisitos da spec **não** implementados?

**Se não convergiu:** identifique gaps → atualize tasks (ou spec/plan se necessário) → implemente → converge de novo.

---

## 6. SDD vs outras abordagens

| Abordagem | Foco | Relação com SDD |
|---|---|---|
| **Waterfall** | Spec grande upfront, depois código | SDD compartilha a ideia de spec-first, mas é iterativo e leve |
| **Agile / Scrum** | User stories, sprints | SDD formaliza stories + critérios de aceite como artefatos versionáveis |
| **TDD** | Testes antes do código | Complementar — SDD define *o quê* testar; TDD define *como* garantir |
| **BDD** | Comportamento em linguagem natural | Muito próximo — Gherkin/scenarios são uma forma de spec |
| **PRD tradicional** | Documento de produto | SDD torna o PRD **executável** pela IA, não só legível por humanos |
| **Vibe coding** | Prompt → código direto | O oposto — SDD estrutura antes de gerar |

---

## 7. Quando usar SDD

### Use SDD quando:

- A feature tem **requisitos claros** (ou você quer forçá-los a ficar claros)
- O escopo é **não-trivial** (mais de um arquivo, mais de uma sessão)
- Você trabalha com **IA** e quer resultados previsíveis
- Precisa de **rastreabilidade** (spec → código)
- Vai retomar o trabalho **dias/semanas depois**
- Trabalha em **equipe** e precisa alinhar intenção

### Não precisa de SDD completo quando:

- Bug trivial de uma linha
- Prototipagem rápida descartável ("só quero ver se funciona")
- Script de automação de uso único
- Spike técnico para explorar viabilidade

> SDD não proíbe experimentação — ele separa **exploração** de **construção**. Explore livremente; quando for construir de verdade, especifique.

---

## 8. Como aplicar SDD manualmente (sem nenhuma ferramenta)

Você não precisa de ferramenta dedicada, CLI ou slash commands. A essência cabe em **5 arquivos Markdown** no seu repositório:

```
projeto/
├── .specify/                    # ou docs/sdd/ — onde quiser
│   ├── constitution.md          # Fase 0
│   └── specs/
│       └── feature-x/
│           ├── spec.md          # Fase 1
│           ├── plan.md          # Fase 2
│           └── tasks.md         # Fase 3
```

### Fluxo manual com IA (exemplo no Cursor)

1. **Escreva** `constitution.md` com as regras do projeto
2. **Escreva** `spec.md` descrevendo a feature (só o quê/por quê)
3. **Peça à IA:** *"Leia constitution.md e spec.md. Faça perguntas de clarificação antes de prosseguir."*
4. **Escreva** `plan.md` (você decide a stack, ou pede à IA sugestões **baseadas na spec**)
5. **Peça à IA:** *"Gere tasks.md a partir de plan.md, com tarefas atômicas e verificáveis."*
6. **Peça à IA:** *"Execute a tarefa 1 de tasks.md. Não avance para a tarefa 2."*
7. Repita até concluir
8. **Peça à IA:** *"Compare o código implementado com spec.md. Liste gaps e sugira tasks de correção."*

Esse é SDD puro — uma CLI como o **GoSpecify** apenas **automatiza** esse fluxo com templates e comandos.

---

## 9. Princípios para não perder a essência

### 1. Spec não é código disfarçado

Se sua "spec" já diz `use React com Zustand`, você pulou a fase 1.

### 2. Plano não inventa funcionalidade

Se o plano adiciona features que não estão na spec, volte e atualize a spec **primeiro**.

### 3. Tarefas são contratos pequenos

Uma tarefa que diz "implementar backend" é grande demais. Quebre até cada uma ser verificável em minutos/horas.

### 4. Convergência não é opcional

Sem convergência, você volta ao vibe coding — código existe, mas ninguém sabe se atende a intenção.

### 5. Constitution é estável; spec é por feature

Não reescreva a constitution a cada feature. Specs são descartáveis/aprovadas por feature.

### 6. IA é executor, não product owner

A IA executa spec/plan/tasks. **Você** (ou o PO) define a intenção. Não delegue "o que construir" à IA.

---

## 10. Exemplo completo (mini feature)

### Constitution (trecho)

```markdown
- Testes unitários obrigatórios para regras de negócio
- Sem dependências externas desnecessárias
- UI responsiva (mobile-first)
- Dados sensíveis nunca em logs
```

### Spec

```markdown
## Feature: Lista de tarefas pessoal

### Problema
Usuários precisam anotar tarefas rápidas sem criar conta ou instalar app.

### User Stories
- Como usuário, quero adicionar uma tarefa com texto livre, para registrar pendências.
- Como usuário, quero marcar tarefa como concluída, para acompanhar progresso.
- Como usuário, quero ver tarefas pendentes e concluídas separadas, para foco no que falta.

### Critérios de Aceite
- [ ] Adicionar tarefa com Enter ou botão
- [ ] Marcar/desmarcar como concluída
- [ ] Tarefas persistem após recarregar a página
- [ ] Lista vazia mostra mensagem amigável

### Fora de Escopo
- Autenticação
- Compartilhamento entre usuários
- Prazos/deadlines
```

### Plan

```markdown
## Stack
- HTML + CSS + JavaScript vanilla
- localStorage para persistência
- Sem framework, sem build step

## Estrutura
- index.html — markup
- styles.css — layout responsivo
- app.js — lógica (CRUD tarefas, render, persistência)

## Modelo de Dados
{ id: uuid, text: string, done: boolean, createdAt: ISO8601 }
```

### Tasks

```markdown
- [ ] T1: Criar HTML com input, botão e duas listas (pendentes/concluídas)
- [ ] T2: Implementar adicionar tarefa (validar texto não vazio)
- [ ] T3: Implementar toggle done/undone
- [ ] T4: Implementar persistência em localStorage (load on init, save on change)
- [ ] T5: Implementar estado vazio com mensagem
- [ ] T6: Escrever testes para funções puras (add, toggle, filter)
```

### Convergência (checklist final)

```markdown
- [x] Adicionar tarefa funciona
- [x] Toggle funciona
- [x] Persiste após reload
- [x] Estado vazio ok
- [x] Testes passando
- [x] Nenhuma feature fora de escopo implementada
→ CONVERGIU ✓
```

---

## 11. SDD em projetos existentes (brownfield)

SDD não é só para projetos do zero. Em código legado:

1. **Constitution** — documente (ou descubra) as regras reais do projeto
2. **Spec da mudança** — descreva apenas o delta (nova feature ou correção)
3. **Plan** — respeite arquitetura existente; não proponha reescrita total
4. **Tasks** — inclua "entender código existente" como tarefa explícita
5. **Converge** — verifique que a mudança não quebrou comportamento existente

---

## 12. Resumo visual

```
                    ┌─────────────────┐
                    │  CONSTITUTION   │  ← regras imutáveis do projeto
                    └────────┬────────┘
                             │ governa
                    ┌────────▼────────┐
                    │      SPEC       │  ← o quê + por quê (sem tech)
                    └────────┬────────┘
                             │ informa
                    ┌────────▼────────┐
                    │      PLAN       │  ← como (stack, arquitetura)
                    └────────┬────────┘
                             │ decompõe
                    ┌────────▼────────┐
                    │     TASKS       │  ← passos atômicos
                    └────────┬────────┘
                             │ executa
                    ┌────────▼────────┐
                    │ IMPLEMENTATION  │  ← código
                    └────────┬────────┘
                             │ valida
                    ┌────────▼────────┐
                    │   CONVERGENCE   │  ← spec ≡ código ?
                    └────────┬────────┘
                             │
                    ┌────────▼────────┐
                     Não → volta     │
                     Sim → done ✓   │
                    └─────────────────┘
```

---

## 13. Uma frase para lembrar

> **SDD é a disciplina de tornar sua intenção explícita, versionável e executável — antes de escrever uma linha de código.**

Ferramentas SDD, templates e slash commands são **atalhos** para esse princípio. A essência é sua: **pense antes, especifique, decomponha, implemente, verifique**.

---

## Referências para aprofundar

- [GoSpecify — README](./README.md) — CLI SDD deste projeto
- [Effective Go](https://go.dev/doc/effective_go) — boas práticas Go (stack do GoSpecify)
- Conceitos relacionados: BDD (Behavior-Driven Development), PRDs, User Story Mapping
