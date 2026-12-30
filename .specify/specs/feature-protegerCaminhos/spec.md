# Feature: Proteger caminhos contra edição do agente

> **Slug:** `feature-protegerCaminhos`
> **Fase SDD:** Specify (o quê e por quê)
> **Backlog:** M20

---

## 1. Problema

Regras como "não alterar o core sem aprovação" são só texto: dependem de o agente obedecer.

---

## 2. Histórias de usuário

- Como mantenedor, quero listar caminhos que o agente não edita, para proteger código de terceiros ou gerado.
- Como desenvolvedor, quero liberar um caminho pontualmente, para autorizar uma mudança necessária.
- Como time sem essa necessidade, quero que nada mude no meu fluxo.

---

## 3. Critérios de aceite

- [x] **CA-01** — Projetos Cursor recebem o hook no `init` e no `upgrade-skills`; outras integrações, não
- [x] **CA-02** — Sem caminho listado, nada é bloqueado e o binário não é necessário
- [x] **CA-03** — Criar, editar ou excluir um caminho listado é negado, com orientação ao agente
- [x] **CA-04** — O agente não altera a lista, a liberação nem o hook
- [x] **CA-05** — O usuário libera caminhos em um arquivo local não versionado
- [x] **CA-06** — Se não for possível verificar, a edição é negada
- [x] **CA-07** — `hooks.json` e a lista do projeto nunca são sobrescritos
- [x] **CA-08** — Um `hooks.json` próprio é mantido e o usuário é avisado de como ativar

---

## 4. Fora de escopo

- Bloquear comandos de terminal
- Hooks de outros assistentes
- Mesclar automaticamente um `hooks.json` existente
