# Feature: Skills com conteúdo mais rico

> **Slug:** `feature-skillsRicas`  
> **Fase SDD:** Specify (o quê e por quê — sem decisões técnicas)  
> **Referência:** constitution em `.specify/constitution.md` (seções 6, 8 e 10)  
> **Backlog:** M03

---

## 1. Contexto e problema

As skills e comandos gerados pelo GoSpecify já têm identidade estável (frontmatter YAML no M01) e podem ser atualizados em projetos existentes (`upgrade-skills` no M02). O **corpo** dessas skills, porém, ainda é mínimo: uma instrução curta, o nome do projeto e a lista de caminhos dos artefatos SDD.

Na prática, o agente (ou o humano que aciona a skill) recebe pouca orientação sobre:

- o que fazer **nesta fase** do fluxo SDD
- o que **não** fazer (ex.: pular plan, misturar tech na spec, implementar várias tasks de uma vez)
- qual artefato ler/escrever e em que ordem
- como a fase se encaixa no fluxo completo (`constitution` → `specify` → `plan` → `tasks` → `implement` → `converge`)

Sem esse conteúdo, o time depende de prompts manuais ou de memória do chat. Skills “magras” reduzem o valor do GoSpecify como guia operacional do SDD, mesmo com metadados corretos.

---

## 2. Objetivo

Enriquecer o conteúdo gerado de cada skill/comando gerenciado (`constitution`, `specify`, `plan`, `tasks`, `implement`, `converge`) com orientação operacional clara por fase — passo a passo, avisos de anti-padrão e referência ao fluxo SDD — mantendo o frontmatter existente, o suporte a idiomas (`en`, `pt`, `es`) e a capacidade de propagar o novo texto via `gospecify upgrade-skills`.

---

## 3. Valor esperado

- Agente e humano sabem **como executar** cada fase, não só o título dela
- Menos pulo de etapas e menos mistura de “o quê” com “como”
- Projetos novos (`init`) e antigos (`upgrade-skills`) recebem o mesmo conteúdo rico
- Melhor alinhamento com a constitution e com o método SDD do projeto

---

## 4. User stories

### US-01 — Orientação por fase

**Como** usuário que aciona uma skill (ex.: `gospecify-specify`),  
**quero** ver passos concretos do que fazer nesta fase,  
**para** produzir o artefato certo sem reinventar o fluxo a cada conversa.

### US-02 — Avisos contra anti-padrões

**Como** mantenedor do time,  
**quero** que as skills alertem explicitamente (ex.: não pular plan, não colocar stack na spec, não implementar várias tasks de uma vez),  
**para** reduzir desvios comuns ao usar IA.

### US-03 — Contexto do fluxo SDD

**Como** usuário novo no método,  
**quero** que cada skill lembre onde a fase se encaixa no fluxo completo e quais artefatos consultar,  
**para** não perder o fio entre constitution, spec, plan e tasks.

### US-04 — Mesmo conteúdo em todos os idiomas e layouts

**Como** usuário em `pt` / `en` / `es`, com Cursor ou `generic`,  
**quero** conteúdo rico coerente no meu idioma,  
**para** que a experiência não dependa só do inglês nem só de `SKILL.md`.

### US-05 — Propagação em projetos existentes

**Como** mantenedor de um projeto já inicializado,  
**quero** obter o conteúdo rico rodando `upgrade-skills` (sem `init --force`),  
**para** atualizar skills versionadas sem perder constitution nem specs.

---

## 5. Critérios de aceite

- [x] **CA-01** — Cada skill/comando gerenciado passa a incluir, além da instrução principal, um **passo a passo** adequado à fase
- [x] **CA-02** — Cada skill/comando inclui **avisos** explícitos relevantes à fase (ex.: specify sem tech; não pular plan; implement uma task por vez)
- [x] **CA-03** — Cada skill/comando referencia o **fluxo SDD** (ordem das fases) e os caminhos dos artefatos pertinentes
- [x] **CA-04** — O frontmatter YAML (`name`, `description`) das integrações LayoutSkills continua presente e válido
- [x] **CA-05** — O conteúdo rico está disponível em `en`, `pt` e `es`, com fallback para inglês quando o locale for desconhecido
- [x] **CA-06** — Integrações Cursor / Copilot / Claude e `generic` recebem o conteúdo enriquecido no respectivo formato (com ou sem frontmatter, conforme layout atual)
- [x] **CA-07** — `gospecify init` gera skills/comandos já com o conteúdo rico
- [x] **CA-08** — `gospecify upgrade-skills` propaga o conteúdo rico para projetos existentes sem alterar `constitution.md` nem `.specify/specs/**`
- [x] **CA-09** — O texto permanece legível e acionável (não vira manual gigante); cabe em uso típico de skill/agente
- [x] **CA-10** — README e/ou CHANGELOG registram a melhoria de conteúdo das skills

---

## 6. Regras de negócio

| ID | Regra |
|---|---|
| **RN-01** | Conteúdo rico é **por fase**; cada skill fala do seu papel, sem substituir as outras |
| **RN-02** | Avisos devem reforçar a separação SDD: intenção antes de tech; fases em ordem |
| **RN-03** | Não exigir nova flag ou configuração para obter o conteúdo rico |
| **RN-04** | Identidade das skills (`gospecify-<fase>`) permanece estável |
| **RN-05** | Projetos brownfield obtêm o conteúdo via `upgrade-skills`, não via recriação forçada do scaffold |
| **RN-06** | Idiomas suportados hoje (`en`, `pt`, `es`) devem permanecer cobertos |
| **RN-07** | Manter simplicidade: enriquecer o útil; não transformar a skill em cópia do manual `SDD-essencia.md` |

---

## 7. Casos de borda

| Cenário | Comportamento esperado |
|---|---|
| Skill `specify` | Passos para escrever o quê/por quê; aviso explícito contra decisões de stack/tech |
| Skill `plan` | Passos para plano técnico alinhado à spec; aviso para não reabrir escopo da spec sem acordo |
| Skill `implement` | Executar uma task por vez; aviso para não pular tasks nem ignorar constitution |
| Skill `converge` | Comparar código vs spec/plan/tasks; listar lacunas |
| Locale desconhecido | Conteúdo rico em inglês (fallback) |
| Projeto antigo após `upgrade-skills` | Skills passam a ter o corpo rico; SDD do usuário intacto |
| Integração `generic` | Comandos markdown enriquecidos, sem `SKILL.md` / sem frontmatter |

---

## 8. Fora de escopo

- Reescrever `SDD-essencia.md` ou embuti-lo inteiro nas skills
- Criar skills novas além das seis fases já gerenciadas
- Alterar o fluxo funcional do CLI (`init`, `create-feat`, `upgrade-skills`) além do necessário para gerar/propagar texto
- Campos extras de frontmatter além dos já existentes
- UI/wizard novo para editar texto de skills no projeto
- Tradução para idiomas além de `en` / `pt` / `es`
- Conteúdo específico de domínio (ex.: regras do amil-service) — isso permanece na constitution do projeto alvo

---

## 9. Riscos e dúvidas

- Equilíbrio entre “rico o bastante” e “longo demais” para o contexto do agente
- Manter `description` do frontmatter curta o suficiente para descoberta, com o detalhe no corpo
- Garantir paridade real entre os três idiomas (não só inglês completo e PT/ES resumidos)
- Evitar contradizer a constitution do GoSpecify ou o manual SDD

---

## 10. Métrica de sucesso

Após `init` ou `upgrade-skills`, ao abrir qualquer skill/comando gerenciado, um usuário (ou agente) consegue seguir a fase com passos e avisos claros, sem prompt extra inventando o método SDD — e projetos brownfield recebem o mesmo ganho sem `init --force`.
