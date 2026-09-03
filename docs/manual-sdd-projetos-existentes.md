# Manual SDD — Projetos já em execução

> Como usar GoSpecify + SDD em repositórios **brownfield** (código legado ou já em produção).  
> Complementa [`SDD-essencia.md`](./SDD-essencia.md) (teoria) e [`README.md`](./README.md) (CLI).

---

## Princípio

**Não peça para a IA preencher spec + plan + tasks + código de uma vez.**

Avance **fase a fase**, revisando cada artefato antes de passar ao próximo:

```
spec  →  plan  →  tasks  →  implement (tarefa a tarefa)  →  converge
```

---

## Prompt inicial que funciona bem

Em vez de “preenche toda a estrutura”, use algo assim:

```text
Estou no projeto amil-service (já em produção).
Nova feature: .specify/specs/feature-validacao-cpf/.
Objetivo: [2–3 frases do que você quer].
Passo 1: leia .specify/constitution.md e explore o código relacionado.
Passo 2: preencha apenas spec.md (o quê/por quê, critérios testáveis, fora de escopo).
Não escreva plan, tasks nem código ainda.
```

Substitua:

- `amil-service` pelo nome do seu projeto
- `feature-validacao-cpf` pelo slug da feature (`gospecify create-feat --feature validacao-cpf`)
- `[2–3 frases do que você quer]` pela intenção em linguagem de negócio

---

## Quando a spec estiver aprovada

```text
Spec aprovada. Agora preencha apenas plan.md, alinhado ao que já existe no amil-service.
```

O plano deve **respeitar a arquitetura atual** — sem propor reescrita total do sistema.

---

## Quando o plan estiver aprovado

```text
Plan aprovado. Quebre em tarefas atômicas em tasks.md.
Inclua uma tarefa explícita para entender o código existente antes de alterar.
Não implemente código ainda.
```

---

## Implementação

Execute **uma tarefa por vez**:

```text
Implemente apenas a tarefa T1 de .specify/specs/feature-validacao-cpf/tasks.md.
Siga .specify/constitution.md. Não avance para T2.
```

Repita para T2, T3, etc.

---

## Convergência (fechamento)

```text
Compare a implementação com spec.md e os critérios de aceite.
Liste o que está atendido, o que falta e o que divergiu da spec.
Não altere código ainda — só o relatório de convergência.
```

---

## Referências

- [SDD — A essência do princípio](./SDD-essencia.md) — seção 11 (brownfield)
- [GoSpecify — README](./README.md) — comandos `init` e `create-feat`
