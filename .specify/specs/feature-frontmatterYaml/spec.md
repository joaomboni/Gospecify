# Feature: Frontmatter YAML nas skills

> **Slug:** `feature-frontmatterYaml`  
> **Fase SDD:** Specify (o quê e por quê — sem decisões técnicas)  
> **Referência:** constitution em `.specify/constitution.md` (seções 6, 8 e 10)

---

## 1. Contexto e problema

Hoje o GoSpecify gera arquivos `SKILL.md` para integrações baseadas em skills, como Cursor, Copilot e Claude. Esses arquivos contêm instruções em Markdown, mas não incluem frontmatter YAML com metadados da skill.

Ferramentas que seguem o padrão Agent Skills usam esse cabeçalho para identificar a skill, entender seu propósito e decidir quando mostrá-la ou invocá-la. Sem frontmatter, a skill ainda pode ser legível para humanos, mas a integração com o agente fica menos explícita, menos previsível e potencialmente menos compatível com o ecossistema.

O problema é mais visível em times que versionam `.cursor/skills/` no repositório e esperam que as skills geradas pelo GoSpecify funcionem prontas para uso, sem edição manual posterior.

---

## 2. Objetivo

Garantir que toda skill gerada pelo GoSpecify para integrações baseadas em skills inclua frontmatter YAML mínimo, válido e útil, preservando o conteúdo em Markdown já existente e mantendo a simplicidade do scaffold atual.

---

## 3. Valor esperado

Com essa melhoria, o usuário deve poder rodar `gospecify init` ou reutilizar skills geradas pelo projeto sem precisar ajustar manualmente cada `SKILL.md` para torná-lo mais compatível com Cursor e com o padrão Agent Skills.

Isso melhora:

- descoberta e entendimento das skills pelo agente
- compartilhamento das skills no Git entre membros do time
- consistência entre as integrações baseadas em skill

---

## 4. User stories

### US-01 — Skill pronta para uso

**Como** usuário do GoSpecify com integração baseada em skills,  
**quero** que cada `SKILL.md` já seja gerado com frontmatter YAML válido,  
**para** não precisar editar manualmente os arquivos após o `init`.

### US-02 — Identidade clara da skill

**Como** membro de um time que compartilha skills no repositório,  
**quero** que cada skill tenha nome e descrição explícitos,  
**para** que humanos e agentes entendam rapidamente seu papel.

### US-03 — Compatibilidade melhor com agentes

**Como** usuário do Cursor ou de ferramentas compatíveis com Agent Skills,  
**quero** que o GoSpecify gere skills mais alinhadas ao padrão esperado,  
**para** melhorar descoberta, seleção e uso das skills no fluxo SDD.

---

## 5. Critérios de aceite

- [x] **CA-01** — Toda integração que gera arquivos `SKILL.md` passa a incluir frontmatter YAML no topo do arquivo
- [x] **CA-02** — O frontmatter contém, no mínimo, os campos `name` e `description`
- [x] **CA-03** — O valor de `name` corresponde ao identificador estável da skill gerada (ex.: `gospecify-specify`)
- [x] **CA-04** — O valor de `description` explica o papel da skill e indica, de forma breve, quando ela deve ser usada
- [x] **CA-05** — Após o frontmatter, o conteúdo atual de instrução em Markdown continua presente e utilizável
- [x] **CA-06** — O comportamento vale para integrações que escrevem skills em `.cursor/skills/`, `.github/skills/` e `.claude/skills/`
- [x] **CA-07** — A integração `generic`, que gera comandos markdown em `.specify/commands/`, continua funcionando sem `SKILL.md`
- [x] **CA-08** — As skills geradas em `en`, `pt` e `es` mantêm frontmatter válido e descrições coerentes no idioma ativo
- [x] **CA-09** — O usuário não precisa fornecer nenhuma nova flag ou configuração para obter esse comportamento

---

## 6. Regras de negócio

| ID | Regra |
|---|---|
| **RN-01** | Toda skill gerada deve ter identidade estável, legível e previsível |
| **RN-02** | O nome da skill deve seguir o diretório/identificador já gerado pelo GoSpecify |
| **RN-03** | O frontmatter da v1 deve ser mínimo; não incluir campos opcionais sem necessidade clara |
| **RN-04** | A melhoria não deve alterar o fluxo funcional das fases SDD (`constitution`, `specify`, `plan`, `tasks`, `implement`, `converge`) |
| **RN-05** | A melhoria não deve exigir configuração adicional do usuário |
| **RN-06** | A saída deve continuar simples, portável e compatível com versionamento em Git |

---

## 7. Casos de borda

| Cenário | Comportamento esperado |
|---|---|
| Skill gerada em português | `description` em português e YAML válido |
| Skill gerada em espanhol | `description` em espanhol e YAML válido |
| Skill gerada em inglês | `description` em inglês e YAML válido |
| Integração `generic` | Nenhum `SKILL.md`; comportamento atual preservado |
| Repositório versiona `.cursor/skills/` | Skills geradas já ficam prontas para commit e compartilhamento |

---

## 8. Fora de escopo

- Alterar o conteúdo funcional do fluxo SDD em si
- Criar novas skills além das já geradas pelo GoSpecify
- Suportar todos os campos possíveis do padrão Agent Skills nesta primeira entrega
- Migrar o projeto para `.agents/skills/`
- Criar automação de upgrade de skills já existentes em repositórios inicializados
- Redesenhar o texto completo das instruções das skills além do necessário para acomodar o frontmatter

---

## 9. Riscos e dúvidas

- Confirmar quais campos mínimos trazem melhor compatibilidade prática no Cursor
- Decidir o nível ideal de detalhe da `description` sem torná-la longa demais
- Garantir que a formatação permaneça válida e consistente em todos os idiomas suportados

---

## 10. Métrica de sucesso

Após rodar `gospecify init` com uma integração baseada em skills, os arquivos `SKILL.md` devem sair prontos para uso e compartilhamento, sem edição manual, com melhor descoberta e compreensão pelo agente.
