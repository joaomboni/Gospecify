# Constitution — GoSpecify

> Princípios de governança do projeto. Estáveis entre features; alterações exigem consenso explícito.

---

## 1. Propósito do projeto

Construir uma **CLI de terminal** para o fluxo **Spec-Driven Development (SDD)**, escrita em **Go (Golang)**, com foco em:

- Portabilidade real: **Linux**, **FreeBSD**, **macOS** e **Windows**
- Binário único, distribuível, sem runtime externo (sem Python, Node, JVM, etc.)
- Scaffolding SDD local (`.specify/`) e integração com assistentes de IA

---

## 2. Qualidade de código

- **Go idiomático**: seguir [Effective Go](https://go.dev/doc/effective_go), [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) e convenções do ecossistema (`golangci-lint` sem issues bloqueantes no CI).
- **Modularidade**: separar CLI (`cmd/`), domínio SDD e scaffold em pacotes `internal/`; APIs públicas reutilizáveis em `pkg/` apenas se necessário.
- **Erros explícitos**: retornar `error` com contexto (`fmt.Errorf("...: %w", err)`); mensagens acionáveis para o usuário; nunca expor stack traces brutos na CLI.
- **Documentação**: comentários em exports públicos; README e exemplos de uso; comentários apenas onde a intenção não for óbvia.

---

## 3. Testes

- **Testes unitários obrigatórios** (`testing` + table-driven tests) para regras de negócio, parsing, resolução de templates e geração de scaffolding.
- **Testes de integração** para comandos CLI críticos (`init`, seleção de integração, geração de arquivos).
- **Testes cross-platform** via CI (Linux + Windows no mínimo; macOS quando disponível).
- Nenhuma feature mergeada sem testes que cubram o comportamento prometido na spec.

---

## 4. Dependências

- **Sem dependências externas desnecessárias** — cada módulo Go adicionado deve justificar peso, manutenção e superfície de segurança.
- Preferir bibliotecas maduras, bem mantidas e com suporte multiplataforma; priorizar stdlib quando suficiente.
- Evitar cgo na v1; se inevitável, documentar requisitos por SO.
- Templates e assets **embutidos no binário** (`//go:embed`) para portabilidade e instalação simples.

---

## 5. Portabilidade e distribuição

- Compilar com **Go stable** (1.22+); targets mínimos: `linux/amd64`, `linux/arm64`, `windows/amd64`, `darwin/amd64`, `darwin/arm64`, `freebsd/amd64`.
- Caminhos de arquivo via `path/filepath` e `os`; nunca hardcodar separadores `/` ou `\`.
- Cross-compile nativo: `GOOS=<os> GOARCH=<arch> go build ./cmd/gospecify`.
- Scripts de instalação opcionais; **instalação primária via binário ou `go install`**.
- Comportamento idêntico entre SOs salvo diferenças documentadas (ex.: permissões de arquivo).

---

## 6. Experiência de terminal (CLI UX)

- Interface **CLI clara**: subcomandos previsíveis (`cobra`), `--help` completo, saída legível em terminal 80 colunas.
- Modo **interativo** (wizard) e modo **não-interativo** (flags explícitas) para CI e automação.
- Códigos de saída consistentes: `0` sucesso, `1` erro de uso, `2` erro de execução.
- Mensagens de erro da CLI em **inglês**, **espanhol** ou **português** via `--lang` (default: `en`); persistência com `gospecify lang set`

---

## 7. Segurança e privacidade

- **Dados sensíveis nunca em logs** (tokens, paths home completos desnecessários, conteúdo de specs privadas).
- Validar e sanitizar toda entrada do usuário (nomes de projeto, slugs, paths).
- Não executar código arbitrário durante `init`; apenas copiar/gerar templates estáticos.
- Não hardcodar secrets; configuração local em arquivos ignorados pelo Git (`.gitignore`).

---

## 8. SDD e artefatos

- O repositório **dogfooda** o próprio fluxo SDD: `.specify/` é fonte da verdade por feature.
- Templates gerados pelo CLI devem seguir a mesma estrutura: `constitution.md`, `specs/<feature>/spec.md`, `plan.md`, `tasks.md`.
- O CLI **não substitui** a spec — apenas scaffold, validação e automação do fluxo.

---

## 9. Observabilidade

- Logging estruturado opcional (`--verbose`); default silencioso e amigável.
- Hooks para detectar uso anômalo (ex.: muitas falhas de `init` seguidas) — preparar extensão futura, sem bloquear v1.

---

## 10. Documentação (obrigatória)

- **README.md é a fonte primária para o usuário** — instalação, comandos, integrações, fluxo SDD e links devem estar sempre atualizados.
- **CHANGELOG.md registra toda alteração relevante** — formato [Keep a Changelog](https://keepachangelog.com/pt-BR/1.0.0/); nenhum merge sem entrada em `[Unreleased]` quando aplicável.
- **Nenhuma feature mergeada** sem atualizar README (se afeta uso) + CHANGELOG + artefatos SDD (spec/plan/tasks) quando comportamento muda.
- Novos comandos, flags e integrações exigem: README (tabela de comandos), `--help` coerente e CHANGELOG.
- Breaking changes exigem destaque no CHANGELOG e seção explícita no README.
- Exemplos no README devem ser **testáveis** — comandos copiáveis que funcionam na versão documentada.

---

## 11. Fora dos princípios (explicitamente)

- Não é objetivo da v1 implementar catálogo remoto de extensões, presets, bundles ou dezenas de integrações de agentes.
- Não é objetivo da v1 hospedar agente de IA ou executar implementação automática de código.
- Autenticação, multi-usuário e sync em nuvem ficam **fora de escopo**.
