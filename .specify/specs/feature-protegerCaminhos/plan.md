# Plano — feature-protegerCaminhos

> Implementa a `spec.md` deste diretório.

---

## 1. Abordagem

| Parte | Arquivo | Decisão |
|---|---|---|
| Hook | `.cursor/hooks.json` gerado | `preToolUse`, matcher `^(Write|Delete)$`, `failClosed: true` |
| Script | `.cursor/hooks/gospecify-guard.sh` | Libera sem chamar o binário quando a lista não tem linha ativa |
| Decisão | `internal/guard` | Compara o caminho escrito e o resolvido (symlinks) com a lista |
| CLI | `gospecify guard` | Lê o payload no stdin (limite de 32 MB) e responde JSON; negação é registrada em stderr |
| Scaffold | `internal/scaffold/hook_content.go` | `protected-paths` fora de `managed.json`; `hooks.json` é do projeto |

Verificado no código do Cursor instalado: edição chega como `Write`, exclusão como `Delete`, caminho em `tool_input.file_path`, e o agente recebe `user_message`. A documentação informa que `ask` não é aplicado em `preToolUse`; por isso `deny`.

---

## 2. Riscos

- Terminal contorna o bloqueio.
- Windows sem `sh` bloqueia todas as edições (`failClosed`).
- Mudança no formato do payload passa a negar edições em projetos com lista ativa.

---

## 3. Estratégia de testes

- Unitários: `internal/guard/guard_test.go`, `internal/scaffold/hook_test.go`
- Integração: `TestGuardCLI` executa o script com o binário real
- Manual: acionar o hook dentro do Cursor
- Comando: `go test ./...`
