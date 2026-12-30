# Feature: Proteger skills editadas e reforçar o fluxo SDD

> **Slug:** `feature-protegerSkills`  
> **Fase SDD:** Specify (o quê e por quê)  
> **Backlog:** M19

---

## 1. Problema

- Times adaptam as skills ao projeto (ex.: gate de testes no `amil-service`), e `upgrade-skills` apaga essas adaptações sem avisar.
- As skills não exigem executar os testes, ligar tarefas a critérios nem registrar a convergência.
- Fora das skills, nada orienta o agente a ler a constitution.

---

## 2. Histórias de usuário

- Como mantenedor, quero atualizar as skills sem perder o que editei, para receber melhorias com segurança.
- Como desenvolvedor, quero que o agente comprove cada critério, para confiar no que ele marca como pronto.
- Como time, quero que a constitution valha também em chats comuns, para manter o mesmo padrão.

---

## 3. Critérios de aceite

- [x] **CA-01** — `upgrade-skills` não altera arquivo editado e informa quais pulou
- [x] **CA-02** — A proteção continua valendo em execuções seguintes
- [x] **CA-03** — `--force` sobrescreve os arquivos editados
- [x] **CA-04** — `--dry-run` mostra o que seria atualizado e pulado, sem gravar
- [x] **CA-05** — Arquivo sem registro de origem é tratado como editado
- [x] **CA-06** — Projetos Cursor recebem uma rule que aponta para a constitution; as outras integrações, não
- [x] **CA-07** — As skills cobrem gate de testes, critérios numerados, parada sem artefato anterior e `CONVERGENCE.md`, em en/pt/es
- [x] **CA-08** — Constitution e specs do projeto não são alteradas pelo upgrade

---

## 4. Fora de escopo

- Merge automático entre a versão editada e a nova
- Mudar o comportamento de `init --force`
- Hooks, subagentes, `status` e `doctor`
