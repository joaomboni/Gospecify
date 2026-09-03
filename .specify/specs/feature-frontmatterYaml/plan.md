# Plan — feature-frontmatterYaml

> Plano técnico para **GoSpecify**. Implementa a spec deste diretório.

---

## 1. Objetivo técnico

Fazer com que as integrações que geram `SKILL.md` passem a incluir frontmatter YAML mínimo (`name` e `description`) sem alterar o comportamento da integração `generic` e sem quebrar o conteúdo Markdown já produzido.

---

## 2. Estado atual

Hoje o conteúdo das skills é montado em `internal/scaffold/renderer.go` pela função `SkillContent()`. Ela retorna apenas Markdown puro, começando com um título `# gospecify-<step>`, seguido por descrição e caminhos dos artefatos SDD.

A gravação dessas skills ocorre em `internal/scaffold/writer.go`, dentro de `writeIntegrationFiles()`, para as integrações com layout `LayoutSkills`:

- `.cursor/skills/`
- `.github/skills/`
- `.claude/skills/`

A integração `generic` usa `LayoutCommands` e gera arquivos markdown em `.specify/commands/`, portanto não deve ser afetada por esta feature.

---

## 3. Estratégia

### 3.1 Geração do frontmatter

Expandir `SkillContent()` para gerar, no topo do `SKILL.md`, um bloco YAML com:

- `name`
- `description`

O `name` será derivado do identificador já existente da skill (`gospecify-<step>`), preservando a estabilidade do nome entre execuções e repositórios.

A `description` será gerada a partir do papel da skill em cada idioma, usando o catálogo textual já existente em `skillCommands` e `skillLocales`.

### 3.2 Corpo da skill

Após o frontmatter, manter o corpo Markdown atual com:

- identificação do projeto
- instrução principal da skill
- caminhos dos artefatos SDD

Se necessário, ajustar o título ou a ordem das seções para evitar redundância excessiva com o campo `name`, mas sem descaracterizar o conteúdo já entregue hoje.

### 3.3 Escopo por integração

Aplicar a mudança apenas às integrações com `LayoutSkills`. A integração `generic` continuará gerando comandos markdown simples, sem `SKILL.md` e sem frontmatter YAML.

---

## 4. Arquivos afetados

| Arquivo | Papel da mudança |
|---|---|
| `internal/scaffold/renderer.go` | Gerar frontmatter YAML e corpo da skill |
| `internal/scaffold/scaffold_test.go` ou teste dedicado | Validar render de skills com frontmatter |
| `internal/cli/cli_test.go` | Validar que `init` continua gerando estrutura esperada |
| `README.md` | Atualizar documentação se o formato das skills mudar de forma relevante |
| `CHANGELOG.md` | Registrar a melhoria |

---

## 5. Decisões técnicas

| Tema | Decisão |
|---|---|
| Campos da v1 | Apenas `name` e `description` |
| Idiomas | Reutilizar `en`, `pt`, `es` já suportados |
| Compatibilidade | Fallback para inglês continua válido |
| Integração `generic` | Sem mudanças |
| Configuração nova | Não haverá |

---

## 6. Estratégia de testes

### Unit

- Verificar que `SkillContent("specify", ..., "pt")` inclui frontmatter YAML
- Verificar que o `name` gerado corresponde a `gospecify-specify`
- Verificar que a `description` muda conforme o idioma
- Verificar fallback para inglês quando locale for desconhecido

### Integração

- Rodar `init` com `cursor-agent` e validar que o arquivo `SKILL.md` contém frontmatter
- Garantir que `generic` continua gerando markdown sem regressão funcional

---

## 7. Riscos técnicos

- Gerar YAML inválido por caracteres especiais na `description`
- Repetição excessiva entre frontmatter e corpo da skill
- Ajustar o formato sem impactar testes existentes que assumam conteúdo anterior

---

## 8. Critério de pronto

Esta feature estará pronta quando as skills geradas para Cursor, Copilot e Claude saírem com frontmatter YAML válido, mantiverem o conteúdo SDD atual em Markdown e passarem por testes automatizados sem regressão na integração `generic`.
