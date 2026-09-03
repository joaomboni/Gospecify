# Plan — Feature: Criação do Projeto

> Plano técnico para a CLI GoSpecify (Go). Implementa a spec `feature-criacaoDoProjeto`.

---

## 1. Objetivo técnico

Entregar o comando **`gospecify init`** que:

1. Cria a estrutura SDD (`.specify/`) em um diretório alvo
2. Permite ao usuário **selecionar o assistente de IA** (integração)
3. Gera os **artefatos iniciais** (constitution, spec, plan, tasks) a partir de templates
4. Instala arquivos de integração específicos do agente escolhido (ex.: skills/commands no Cursor)

---

## 2. Stack

| Camada | Escolha | Motivo |
|---|---|---|
| Linguagem | **Go 1.22+** | Binário único, cross-compile trivial, manutenção simples |
| CLI parser | **spf13/cobra** | Padrão de mercado em Go, subcomandos, help automático |
| Serialização | **BurntSushi/toml** | Config legível; stdlib não cobre TOML nativamente |
| Erros | **stdlib** (`fmt.Errorf`, `%w`) | Idiomático; erros tipados em `internal/domain` quando necessário |
| Paths / FS | **stdlib** (`path/filepath`, `os`) | Cross-platform sem deps extras |
| Terminal interativo | **AlecAivazis/survey/v2** | Seleção de integração, confirmações |
| Templates | **stdlib** (`text/template`) ou substituição simples | Variáveis `{{.ProjectName}}`, `{{.Integration}}` |
| Embed assets | **go:embed** | Templates embutidos no binário |
| FS atômico | **os.MkdirTemp** + rename | Evitar estado parcial se `init` falhar |
| Testes CLI | **os/exec** + **testing** | Executar binário compilado em temp dir |
| Lint / fmt | **golangci-lint**, **gofumpt** | Qualidade contínua |

**Fora da v1:** TUI completa (`bubbletea`), async networking, banco de dados.

---

## 3. Arquitetura

### 3.1 Layout do repositório

```
GoSpecify/
├── go.mod
├── go.sum
├── README.md
├── .specify/                          # dogfooding SDD
├── templates/                         # embed via go:embed
│   ├── constitution.md.tmpl
│   ├── spec.md.tmpl
│   ├── plan.md.tmpl
│   ├── tasks.md.tmpl
│   └── integrations/
│       ├── cursor/
│       ├── copilot/
│       └── claude/
├── cmd/
│   └── gospecify/
│       └── main.go                    # entrypoint mínimo
├── internal/
│   ├── cli/
│   │   ├── root.go                    # cobra root + flags globais
│   │   ├── init.go                    # subcomando init
│   │   └── integration.go             # subcomando integration list
│   ├── domain/
│   │   ├── project.go                 # InitOptions, validação
│   │   └── integration.go             # Integration type, metadados
│   └── scaffold/
│       ├── embed.go                   //go:embed templates
│       ├── renderer.go                # render templates
│       └── writer.go                  # escrita atômica de arquivos
└── internal/scaffold/scaffold_test.go
    internal/domain/domain_test.go
    internal/cli/cli_test.go
```

### 3.2 Fluxo do `gospecify init`

```
Usuário executa: gospecify init [NAME] [flags]
        │
        ▼
Validar NAME (slug seguro, sem path traversal)
        │
        ▼
Resolver diretório alvo (--here | NAME | cwd/NAME)
        │
        ▼
[interativo] Selecionar integração (Cursor, Copilot, Claude, Generic)
        │
        ▼
Verificar conflitos (--force para sobrescrever managed files)
        │
        ▼
Criar .specify/ + specs/<feature-inicial>/
        │
        ▼
Renderizar templates → constitution, spec, plan, tasks
        │
        ▼
Copiar integração → .cursor/skills/ (ou path do agente)
        │
        ▼
Escrever .specify/config.toml (integration, versão CLI, data)
        │
        ▼
Exibir próximos passos (stdout)
```

### 3.3 Modelo de configuração (`.specify/config.toml`)

```toml
version = "1"
created_at = "2026-09-01T16:00:00Z"
cli_version = "0.1.0"
default_integration = "cursor-agent"
project_name = "meu-projeto"

[integrations]
installed = ["cursor-agent"]
```

### 3.4 Integrações v1 (MVP)

| Key | Diretório alvo | Formato |
|---|---|---|
| `cursor-agent` | `.cursor/skills/gospecify-*/` | SKILL.md por comando |
| `copilot` | `.github/skills/gospecify-*/` | SKILL.md |
| `claude` | `.claude/skills/gospecify-*/` | SKILL.md |
| `generic` | `.specify/commands/` | Markdown genérico |

Cada skill referencia o fluxo SDD: constitution → specify → plan → tasks → implement → converge.

### 3.5 Interface de integração (Go)

```go
type Integration interface {
    Key() string
    DisplayName() string
    TargetDir() string
    Install(projectRoot string) error
}
```

Implementações concretas em `internal/domain/integration.go`; registro em mapa para lookup por key.

---

## 4. Comandos CLI (v1)

```bash
gospecify init [NAME]              # criar projeto SDD
gospecify init --here              # inicializar diretório atual
gospecify init --integration <key> # não-interativo
gospecify init --force             # sobrescrever arquivos managed
gospecify init --non-interactive   # sem prompts (CI)
gospecify integration list         # listar integrações disponíveis
gospecify --version
gospecify --help
```

**Escopo v1:** apenas `init` + `integration list`. Outros subcomandos (upgrade, extension) ficam para features futuras.

---

## 5. Estrutura gerada no projeto alvo

```
<projeto>/
├── .specify/
│   ├── config.toml
│   ├── constitution.md
│   └── specs/
│       └── <feature-slug>/
│           ├── spec.md
│           ├── plan.md
│           └── tasks.md
├── .cursor/skills/          # se integração cursor
│   ├── gospecify-constitution/SKILL.md
│   ├── gospecify-specify/SKILL.md
│   ├── gospecify-plan/SKILL.md
│   ├── gospecify-tasks/SKILL.md
│   ├── gospecify-implement/SKILL.md
│   └── gospecify-converge/SKILL.md
└── .gitignore               # merge: .specify/local/, secrets
```

---

## 6. Estratégia de testes

| Tipo | O quê |
|---|---|
| Unit | Table-driven: validação de slug, render de template, merge de `.gitignore` |
| Integration | `go test` com `os/exec`: compilar binário, rodar `init` em temp dir, assert arquivos |
| Integration | `--non-interactive --integration cursor-agent` → paths corretos |
| Integration | Falha graciosa se dir existe sem `--force` |
| Cross-platform | CI matrix: ubuntu-latest, windows-latest |

---

## 7. Build e release

- **Desenvolvimento:** `go run ./cmd/gospecify init --here --integration cursor-agent`
- **Build local:** `go build -o gospecify ./cmd/gospecify`
- **Cross-compile:**
  ```bash
  GOOS=linux   GOARCH=amd64 go build -o dist/gospecify-linux-amd64   ./cmd/gospecify
  GOOS=windows GOARCH=amd64 go build -o dist/gospecify-windows-amd64.exe ./cmd/gospecify
  GOOS=darwin  GOARCH=arm64 go build -o dist/gospecify-darwin-arm64  ./cmd/gospecify
  GOOS=freebsd GOARCH=amd64 go build -o dist/gospecify-freebsd-amd64 ./cmd/gospecify
  ```
- **Release:** GitHub Actions → artefatos por GOOS/GOARCH; `-ldflags "-s -w"` para reduzir tamanho
- **Versionamento:** SemVer; versão via `internal/version` ou `-ldflags "-X main.version=..."`; propagada para `--version` e `config.toml`

---

## 8. Riscos e mitigações

| Risco | Mitigação |
|---|---|
| Divergência de paths entre SOs | Testes + `path/filepath` + stdlib `os` |
| Init parcial corrompe projeto | Escrita em temp dir + rename atômico |
| Templates desatualizados | Versionar templates; campo `template_version` em config |
| Integração Cursor muda formato skills | Interface `Integration` desacoplada |
| Binário grande | `-ldflags "-s -w"`; evitar deps pesadas |

---

## 9. Critérios de pronto (plan-level)

- [ ] `go build ./cmd/gospecify` passa em Linux e Windows
- [ ] `gospecify init` gera estrutura completa conforme seção 5
- [ ] Usuário consegue selecionar integração interativamente
- [ ] Modo `--non-interactive` funciona para CI
- [ ] Testes de integração cobrem happy path e erros comuns
- [ ] README documenta instalação e primeiro uso

---

## 10. Features futuras (não implementar agora)

- `gospecify extension add`, `preset add`, `bundle install`
- `gospecify converge` como comando local (validação spec ↔ código)
- Catálogo remoto de integrações
- Auto-update do CLI
