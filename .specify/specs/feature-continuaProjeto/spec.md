# Feature: Continuar projeto (create-feat)

> **Slug:** `feature-continuaProjeto`  
> **Fase SDD:** Specify (o quê e por quê — sem decisões técnicas)  
> **Referência:** constitution em `.specify/constitution.md` (seções 6 e 8)

---

## 1. Contexto e problema

O comando `gospecify init` cria um projeto com uma feature inicial (`feature-inicial`). Quando o desenvolvimento avança, o usuário precisa **adicionar novas features** ao mesmo projeto — como esta `feature-continuaProjeto` — sem repetir todo o scaffolding do `init`.

Hoje não existe comando para isso; o usuário cria pastas e arquivos manualmente, o que quebra consistência e não atualiza `managed.json`.

---

## 2. Objetivo

Permitir que, **dentro de um projeto já inicializado** (com `.specify/`), o usuário crie uma nova feature com scaffold SDD completo (`spec.md`, `plan.md`, `tasks.md`) via:

```bash
gospecify create-feat
```

O nome informado pelo usuário deve ser gravado como **`feature-<nome>`** (slug normalizado).

---

## 3. User stories

### US-01 — Criar feature interativamente

**Como** desenvolvedor em um projeto existente,  
**quero** que o CLI pergunte o nome da nova feature,  
**para** gerar `.specify/specs/feature-<nome>/` sem editar templates manualmente.

### US-02 — Modo não-interativo

**Como** usuário em CI ou script,  
**quero** passar `--feature <nome> --non-interactive`,  
**para** automatizar a criação de features.

### US-03 — Idioma dos templates

**Como** usuário lusófono,  
**quero** que os arquivos gerados respeitem `--lang` ou config salva,  
**para** editar specs no meu idioma.

---

## 4. Critérios de aceite

- [ ] **CA-01** — `gospecify create-feat` dentro de projeto com `.specify/` pergunta o nome da feature (modo interativo)
- [ ] **CA-02** — Nome `continuaProjeto` gera diretório `feature-continuaprojeto` (prefixo `feature-` + slug normalizado)
- [ ] **CA-03** — Cria `spec.md`, `plan.md` e `tasks.md` no diretório da feature
- [ ] **CA-04** — Não altera `constitution.md` nem reinstala skills
- [ ] **CA-05** — Atualiza `.specify/managed.json` com os novos arquivos
- [ ] **CA-06** — Fora de projeto GoSpecify: erro claro (`not a GoSpecify project`)
- [ ] **CA-07** — Feature já existente: erro; `--force` sobrescreve arquivos gerenciados
- [ ] **CA-08** — `--non-interactive` exige `--feature`
- [ ] **CA-09** — Templates gerados no idioma ativo (`en`, `es`, `pt`)
- [ ] **CA-10** — Encontra `.specify/` no diretório atual ou em diretórios pai

---

## 5. Regras de negócio

| ID | Regra |
|---|---|
| **RN-01** | Prefixo `feature-` é adicionado automaticamente se o usuário não informar |
| **RN-02** | Slug normalizado: minúsculas, espaços/underscores → hífen, apenas `[a-z0-9-]` |
| **RN-03** | Validação de slug reutiliza `domain.ValidateSlug` |
| **RN-04** | Nome do projeto lido de `.specify/config.toml` para preencher templates |

---

## 6. Fora de escopo

- Alterar constitution ou config.toml além de managed.json
- Reinstalar ou atualizar skills de integração IA
- Comando para remover ou renomear features
- Wizard multi-step (spec/plan/tasks customizados por tipo de feature)

---

*Gerado manualmente para dogfooding SDD.*
