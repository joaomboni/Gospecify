# Backlog de melhorias — GoSpecify

> Lista priorizada para evoluir o CLI **uma melhoria por vez**.  
> Marque `[x]` ao concluir. Para cada item: `gospecify create-feat` → spec → plan → tasks → implementar.

**Princípio:** manter o GoSpecify **simples e portátil** (binário único em Go). Scaffold + validação na CLI; pensar e codar via skills/IA.

---

## Como usar este backlog

1. Escolha o **próximo item aberto** da seção atual (não pule prioridade sem motivo)
2. Crie a feature SDD: `gospecify create-feat --feature <slug>`
3. Preencha spec → plan → tasks (fase a fase)
4. Implemente, teste, atualize README + CHANGELOG
5. Marque o item aqui como `[x]` e anote a data / versão

---

## Agora (impacto imediato)

- [x] **M01 — Frontmatter YAML nas skills**  
  - Slug sugerido: `feature-frontmatterYaml` (pasta já iniciada em `.specify/specs/`)  
  - Gerar `SKILL.md` com `name` + `description` (padrão Cursor / Agent Skills)  
  - Melhora descoberta e invocação (`/gospecify-specify`, etc.)

- [ ] **M02 — Skills com conteúdo mais rico**  
  - Slug: `feature-skillsRicas`  
  - Passo a passo por fase, avisos (“não pule plan”), referência ao fluxo SDD  
  - Pode ser entregue junto com M01 ou logo após

- [ ] **M03 — LICENSE (MIT)**  
  - Adicionar `LICENSE` na raiz  
  - Atualizar seção Licença no README

- [ ] **M04 — README: manual brownfield + guia de skills**  
  - Linkar `manual-sdd-projetos-existentes.md` no índice  
  - Seção curta: como usar skills no Cursor (ordem das fases)  
  - Atualizar status (create-feat, i18n de templates)

- [ ] **M05 — Release com binários (v0.3.0)**  
  - Fechar `[Unreleased]` no CHANGELOG  
  - Tag `v0.3.0` + publicar artefatos Linux / Windows / macOS / FreeBSD  
  - CI: upload automático na Release (hoje só cross-compila)  
  - Injetar versão via `-ldflags` em `version.Version`

---

## Curto prazo (DX do dia a dia)

- [ ] **M06 — `gospecify status`**  
  - Slug: `feature-status`  
  - Listar features em `.specify/specs/` e progresso básico das tasks (`[ ]` / `[x]`)

- [ ] **M07 — `gospecify doctor`**  
  - Slug: `feature-doctor`  
  - Validar: `.specify/` existe, `config.toml` ok, skills presentes, `.gitignore` com `local/`

- [ ] **M08 — `gospecify upgrade-skills`**  
  - Slug: `feature-upgradeSkills`  
  - Atualizar apenas skills gerenciadas, sem `init --force` no projeto inteiro

- [ ] **M09 — Preservar camelCase no slug (opcional)**  
  - Slug: `feature-slugCamelCase`  
  - Ex.: `continuaProjeto` → `feature-continuaProjeto` (flag ou política documentada)

---

## Médio prazo (fechar o ciclo SDD)

- [ ] **M10 — `gospecify converge`**  
  - Slug: `feature-converge`  
  - Relatório: implementação vs spec / critérios de aceite (já no Planned do CHANGELOG)

- [ ] **M11 — `gospecify use-feat` / feature ativa**  
  - Slug: `feature-useFeat`  
  - Ponteiro de feature atual (evita IA editar a pasta errada)

- [ ] **M12 — `gospecify list-feat`**  
  - Slug: `feature-listFeat`  
  - Listagem simples (pode ser subconjunto de `status`)

- [ ] **M13 — Templates customizáveis no projeto**  
  - Slug: `feature-templatesOverride`  
  - Override em `.specify/templates/` sem recompilar o CLI

---

## Depois (integrações e escala)

- [ ] **M14 — Integração opcional `.agents/skills/`**  
  - Slug: `feature-agentsSkills`  
  - Portabilidade multiagente (não substituir `.cursor/skills/` por default)

- [ ] **M15 — `gospecify integration add`**  
  - Slug: `feature-integrationAdd`  
  - Adicionar/trocar integração depois do `init`

- [ ] **M16 — Script `install.sh`**  
  - Instalação rápida para time interno (`curl | sh` ou equivalente documentado)

- [ ] **M17 — Exemplos em `examples/`**  
  - Demo do output de `init` / estrutura gerada

- [ ] **M18 — Pasta `docs/` de onboarding**  
  - Guia de 1 página para novos usuários do time

---

## Qualidade contínua (pode entrar em qualquer sprint)

- [ ] **Q01 — Snapshots dos templates PT/ES/EN** (evitar regressão de i18n)
- [ ] **Q02 — CI com macOS** no matrix de testes
- [ ] **Q03 — Cobertura mínima no CI**
- [ ] **Q04 — Garantir binário local `gospecify` no `.gitignore`** (já parcialmente coberto)

---

## Ordem sugerida (próximos 5)

| # | Item | Motivo |
|---|---|---|
| 1 | **M01** Frontmatter YAML | Impacto imediato no Cursor / amil-service |
| 2 | **M02** Skills ricas | Complementa M01 |
| 3 | **M03** LICENSE | Base para compartilhar / open source |
| 4 | **M04** README + manuais | Onboarding do time |
| 5 | **M05** Release 0.3.0 | Distribuir binário sem `go build` |

---

## Registro de conclusões

| Item | Feature SDD | Versão | Data |
|---|---|---|---|
| _(exemplo)_ M01 | `feature-frontmatterYaml` | 0.3.0 | AAAA-MM-DD |

---

## Referências

- [`SDD-essencia.md`](./SDD-essencia.md) — método
- [`manual-sdd-projetos-existentes.md`](./manual-sdd-projetos-existentes.md) — brownfield
- [`README.md`](./README.md) — CLI
- [`CHANGELOG.md`](./CHANGELOG.md) — histórico
- [`.specify/constitution.md`](./.specify/constitution.md) — princípios do projeto
