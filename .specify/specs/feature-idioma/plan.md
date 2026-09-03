# Plan — Feature: Idioma

> Plano técnico para i18n da CLI GoSpecify (Go). Implementa a spec `feature-idioma`.

---

## 1. Objetivo técnico

1. Resolver idioma ativo por execução (`--lang` → config global → `en`)
2. Persistir preferência via `gospecify lang set <code>`
3. Exibir preferência via `gospecify lang show`
4. Substituir strings user-facing hardcoded por catálogo i18n embutido (`go:embed`)

---

## 2. Stack

| Camada | Escolha | Motivo |
|---|---|---|
| Linguagem | **Go 1.22+** | Já usado no projeto |
| CLI | **spf13/cobra** | Flag persistente `--lang` no root |
| Config global | **BurntSushi/toml** | Mesmo formato do projeto; arquivo pequeno |
| Traduções | **JSON embutido** + `go:embed` | Simples, sem dep extra; fácil de testar |
| Paths config | **`os.UserConfigDir()`** | Cross-platform (XDG no Linux, equivalentes no macOS/Windows) |
| Testes | **table-driven** + `os/exec` | Validar saída por idioma |

**Sem** `golang.org/x/text/message` na v1 — catálogo chave→string é suficiente para ~30 mensagens.

---

## 3. Arquitetura

### 3.1 Layout (delta sobre o repo atual)

```
internal/
├── i18n/
│   ├── i18n.go              # Locale, T(key), SetLocale, Default
│   ├── resolve.go           # ResolveLang(flag, config) 
│   ├── embed.go             //go:embed locales/*.json
│   └── locales/
│       ├── en.json
│       ├── es.json
│       └── pt.json
├── config/
│   ├── config.go            # UserConfig { Lang string }
│   └── paths.go             # ConfigPath() → ~/.config/gospecify/config.toml
├── cli/
│   ├── root.go              # + flag --lang, init locale no PersistentPreRun
│   ├── lang.go              # subcomando lang set|show
│   ├── init.go              # strings → i18n.T(...)
│   └── integration.go       # strings → i18n.T(...)
└── domain/
    └── ...                  # erros retornados como keys; CLI traduz na borda
```

### 3.2 Resolução de idioma

```
Execução gospecify ...
        │
        ▼
--lang informado? ──sim──► usar code (validar en|es|pt)
        │ não
        ▼
config.toml existe e lang válido? ──sim──► usar lang do arquivo
        │ não
        ▼
default "en"
        │
        ▼
i18n.SetLocale(code) antes de Run dos subcomandos
```

Implementar em `root.go` via `PersistentPreRunE`.

### 3.3 Config global do usuário

**Caminho:** `{UserConfigDir}/gospecify/config.toml`

Exemplos:

- Linux: `~/.config/gospecify/config.toml`
- macOS: `~/Library/Application Support/gospecify/config.toml`
- Windows: `%AppData%/gospecify/config.toml`

```toml
lang = "pt"
```

**Não** alterar `.specify/config.toml` de projetos inicializados.

### 3.4 Catálogo de mensagens

Formato `locales/en.json`:

```json
{
  "init.success.title": "GoSpecify initialized successfully.",
  "init.success.next_steps": "Next steps (SDD workflow):",
  "error.invalid_lang": "unsupported language %q (valid: en, es, pt)",
  "lang.show.active": "Active language: %s (source: %s)"
}
```

API:

```go
func T(key string, args ...any) string
func SetLocale(code string) error
func NormalizeCode(raw string) (string, error) // pt-BR → pt
```

Chaves estáveis; traduções nos 3 JSONs.

### 3.5 Comandos CLI

```bash
gospecify --lang pt init demo --non-interactive --integration cursor-agent
gospecify lang set es
gospecify lang show
gospecify lang set --help
```

Subcomando `lang`:

| Subcmd | Descrição |
|---|---|
| `set <code>` | Persiste idioma na config global |
| `show` | Mostra idioma ativo e origem |

### 3.6 Strings a migrar (v1)

| Arquivo | Exemplos |
|---|---|
| `internal/cli/init.go` | `printSuccess`, prompt survey Message, UsageError |
| `internal/cli/integration.go` | (labels de integração podem permanecer em inglês — nomes de produto) |
| `internal/domain/integration.go` | mensagem `unknown integration` |
| `internal/domain/project.go` | erros de validação de slug |
| `internal/scaffold/writer.go` | erros expostos ao usuário via CLI |
| `cmd/gospecify/main.go` | prefixo `error:` |

**Estratégia:** domain retorna `error` com texto ou typed errors com key; preferir **traduzir na camada CLI** para minimizar diff em domain/scaffold.

### 3.7 Fluxo `lang set`

```
gospecify lang set pt
        │
        ▼
NormalizeCode("pt") → ok
        │
        ▼
MkdirAll config dir
        │
        ▼
Load existing config (merge) ou criar novo
        │
        ▼
Write config.toml com lang = "pt"
        │
        ▼
Mensagem de sucesso traduzida (usar locale pt após set)
```

---

## 4. Estratégia de testes

| Tipo | O quê |
|---|---|
| Unit | `NormalizeCode`, `ResolveLang`, `T()` fallback en |
| Unit | Load/save config global em temp dir (inject path via test helper) |
| Integration | `gospecify --lang pt init ...` → stdout contém string pt conhecida |
| Integration | `lang set es` + `lang show` → exibe es |
| Integration | `--lang xx` → exit 1 |

Mock de config path: variável `ConfigDirOverride` em testes (não exportar; usar build tag ou setter interno).

---

## 5. Riscos e mitigações

| Risco | Mitigação |
|---|---|
| Strings esquecidas sem tradução | Fallback `en`; teste que percorre keys en ⊆ es/pt |
| Config dir sem permissão | Erro claro; não panic |
| Duplicação de mensagens | Centralizar keys em `i18n/keys.go` (constantes) |
| Survey/cobra em inglês | Documentado como fora de escopo |

---

## 6. Critérios de pronto (plan-level)

- [ ] `go test ./...` passa
- [ ] `--lang pt/es/en` altera saída do `init` success
- [ ] `lang set` persiste entre execuções
- [ ] README + CHANGELOG atualizados
- [ ] Nenhuma regressão nos testes de `feature-criacaoDoProjeto`

---

## 7. Versão

Bump **minor** → `0.2.0` (nova capacidade, compatível).

---

## 8. Fora deste plan (futuro)

- Locale auto-detect via `LANG` / `LC_MESSAGES`
- Tradução de `--help` cobra
- Templates SDD gerados no idioma do usuário
