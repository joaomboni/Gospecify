# GoSpecify

> CLI de terminal em Go para **Spec-Driven Development (SDD)** — portável para Linux, FreeBSD, macOS e Windows.

**Status:** v0.2.0 — `init`, `create-feat`, `upgrade-skills`, `integration list`, i18n (`--lang`, `lang set|show`)

---

## Índice

| Seção | O que você encontra |
|---|---|
| [O que é](#o-que-é) | Propósito e público-alvo |
| [Por que usar](#por-que-usar) | Problema que resolve |
| [Instalação](#instalação) | Como obter o binário |
| [Uso rápido](#uso-rápido) | Primeiro comando |
| [Comandos](#comandos) | Referência da CLI |
| [Fluxo SDD](#fluxo-sdd) | Como trabalhar após o `init` |
| [Integrações](#integrações-suportadas) | Assistentes de IA suportados |
| [Estrutura do projeto gerado](#estrutura-do-projeto-gerado) | O que o CLI cria |
| [Estrutura deste repositório](#estrutura-deste-repositório) | Onde está cada coisa |
| [Documentação do projeto](#documentação-do-projeto) | **Política: tudo documentado** |
| [Contribuindo](#contribuindo) | Como alterar o projeto |
| [Changelog](#changelog) | Histórico de alterações |
| [Licença](#licença) | Termos de uso |

---

## O que é

**GoSpecify** é uma ferramenta de linha de comando que inicializa projetos seguindo **Spec-Driven Development**: você define *o quê* e *por quê* antes de codar, com artefatos versionáveis (spec, plan, tasks) e integração pronta para seu assistente de IA (Cursor, Copilot, Claude, etc.).

Não é um agente de IA. É a **estrutura** que torna o desenvolvimento com IA previsível e rastreável.

---

## Por que usar

| Sem SDD | Com GoSpecify |
|---|---|
| Prompts soltos no chat | Specs versionadas no Git |
| IA decide arquitetura sozinha | Você define intenção; IA executa |
| Difícil retomar depois | Artefatos `.specify/` são a memória do projeto |
| Escopo implícito | Critérios de aceite explícitos |

Leia o guia completo do método em [`SDD-essencia.md`](./SDD-essencia.md).

---

## Instalação

Requisitos: **Go 1.22+**

```bash
# Clonar e compilar
git clone https://github.com/gospecify/gospecify.git
cd gospecify
go build -o gospecify ./cmd/gospecify

# Ou instalar globalmente
go install github.com/gospecify/gospecify/cmd/gospecify@latest
```

Verifique:

```bash
gospecify --version
```

### Cross-compile

```bash
GOOS=linux   GOARCH=amd64 go build -o dist/gospecify-linux-amd64   ./cmd/gospecify
GOOS=windows GOARCH=amd64 go build -o dist/gospecify-windows-amd64.exe ./cmd/gospecify
GOOS=darwin  GOARCH=arm64 go build -o dist/gospecify-darwin-arm64  ./cmd/gospecify
GOOS=freebsd GOARCH=amd64 go build -o dist/gospecify-freebsd-amd64 ./cmd/gospecify
```

---

## Uso rápido

```bash
# Novo projeto (modo interativo: pergunta idioma e integração)
gospecify init meu-projeto

# Diretório atual
gospecify init --here

# CI / automação (sem prompts)
gospecify init meu-projeto --non-interactive --integration cursor-agent

# CLI em português (sessão)
gospecify --lang pt init meu-projeto --non-interactive --integration cursor-agent

# Salvar idioma preferido
gospecify lang set pt
gospecify lang show

# Nova feature em projeto existente (modo interativo: pergunta o nome)
cd meu-projeto
gospecify create-feat

# CI / automação
gospecify create-feat --non-interactive --feature continuaProjeto
```

Após o init, edite os artefatos em `.specify/` e use os skills do seu agente de IA para seguir o fluxo SDD.

Para adicionar outra feature depois, use `create-feat` — o nome informado vira `feature-<nome>` em `.specify/specs/`.

Em projetos já inicializados, atualize só os arquivos gerenciados (skills/comandos e, no Cursor, a rule) sem tocar na constitution nem nas specs. Arquivos que você editou são pulados:

```bash
# Pré-visualizar
gospecify upgrade-skills --dry-run

# Aplicar (pula arquivos editados)
gospecify --lang pt upgrade-skills

# Sobrescrever também os editados (descarta suas edições)
gospecify --lang pt upgrade-skills --force
```

---

## Comandos

| Comando | Descrição |
|---|---|
| `gospecify --lang <code>` | Idioma da CLI: `en`, `es`, `pt` (default: `en`) |
| `gospecify lang set <code>` | Salva idioma na config global do usuário |
| `gospecify lang show` | Exibe idioma ativo e origem (flag/config/default) |
| `gospecify init [NAME]` | Cria projeto com estrutura SDD |
| `gospecify init --here` | Inicializa no diretório atual |
| `gospecify init --integration <key>` | Escolhe integração sem prompt |
| `gospecify init --force` | Sobrescreve arquivos gerenciados |
| `gospecify init --non-interactive` | Modo CI (exige `--integration`) |
| `gospecify create-feat` | Adiciona nova feature em projeto existente (pergunta o nome) |
| `gospecify create-feat --feature <nome>` | Nome da feature (gravado como `feature-<nome>`) |
| `gospecify create-feat --non-interactive` | Modo CI (exige `--feature`) |
| `gospecify create-feat --force` | Sobrescreve arquivos gerenciados da feature |
| `gospecify upgrade-skills` | Atualiza skills, comandos e rule gerenciados; pula os editados |
| `gospecify upgrade-skills --force` | Sobrescreve também os arquivos editados (exceto `hooks.json` e `protected-paths`) |
| `gospecify upgrade-skills --dry-run` | Lista o que seria atualizado e pulado, sem gravar |
| `gospecify guard` | Usado pelo hook do Cursor: lê o payload no stdin e responde `allow` ou `deny` |
| `gospecify integration list` | Lista integrações disponíveis |
| `gospecify --version` | Versão do CLI |
| `gospecify --help` | Ajuda geral |

Documentação detalhada de cada flag será adicionada aqui conforme comandos forem implementados. **Toda nova flag ou subcomando exige atualização desta tabela.**

### Idiomas suportados

| Código | Idioma |
|---|---|
| `en` | English (default) |
| `es` | Español |
| `pt` | Português |

Config global: `{UserConfigDir}/gospecify/config.toml` (ex.: `~/.config/gospecify/config.toml` no Linux).

Ordem de resolução: `--lang` → config salva → `en`.

---

## Fluxo SDD

```
constitution  →  spec  →  plan  →  tasks  →  implement  →  converge
     │              │         │         │            │            │
  regras do     o quê/     como      passos       código      valida
   projeto       por quê   técnico   atômicos                  alinhamento
```

1. Edite `.specify/constitution.md` — princípios do projeto
2. Edite `.specify/specs/<feature>/spec.md` — requisitos (sem tech)
3. Edite `plan.md` — stack e arquitetura
4. Edite `tasks.md` — tarefas verificáveis
5. Implemente com seu agente de IA
6. Converja: código atende a spec?

---

## Integrações suportadas

| Key | Agente | Diretório instalado |
|---|---|---|
| `cursor-agent` | Cursor | `.cursor/skills/`, `.cursor/rules/gospecify.mdc`, `.cursor/hooks.json` e `.cursor/hooks/` |
| `copilot` | GitHub Copilot | `.github/skills/` |
| `claude` | Claude Code | `.claude/skills/` |
| `generic` | Qualquer agente | `.specify/commands/` |

Para `cursor-agent`, `copilot` e `claude`, cada `SKILL.md` inclui frontmatter YAML (`name` + `description`) e um **corpo orientativo** por fase: instrução, passo a passo, avisos (ex.: não colocar tech na spec; implementar uma task por vez) e referência ao fluxo SDD. A integração `generic` recebe o mesmo conteúdo rico em comandos Markdown em `.specify/commands/`, sem `SKILL.md`.

Em projetos antigos, use `gospecify upgrade-skills` para regenerar esses arquivos com o formato e o texto atuais do CLI. O comando compara cada arquivo com o hash em `.specify/managed.json`: se foi editado, ou se não há hash registrado, ele é **pulado** e listado na saída. Use `--force` para sobrescrevê-lo. `constitution.md` e `.specify/specs/**` nunca são alterados.

No Cursor, a rule `gospecify.mdc` (`alwaysApply: true`) orienta o agente a ler a constitution também fora das skills.

### Proteção de caminhos (Cursor)

Liste em `.specify/protected-paths` o que o agente não pode editar:

```
# um caminho por linha, relativo à raiz
vendor/
generated/
config/producao.php
```

- Uma pasta protege tudo dentro dela; `*` vale dentro de um nível (`vendor-*`).
- Sem linha ativa (padrão), nada é bloqueado.
- O hook (`.cursor/hooks.json` → `.cursor/hooks/gospecify-guard.sh` → `gospecify guard`) nega criação, edição e exclusão. O agente também não consegue alterar a lista, a liberação nem o próprio hook.
- Para liberar temporariamente, adicione o caminho em `.specify/local/allowed-paths` (não versionado). Apague a linha depois.

Limitações:

- **Comandos de terminal não são bloqueados** (`sed`, scripts, `mv`). A rule pede que o agente não contorne, mas isso não é uma barreira.
- Com caminhos listados, cada dev precisa do `gospecify` no `PATH` ou em `~/go/bin`; sem ele, as edições são bloqueadas.
- O hook usa `sh`. No Windows fora do WSL é preciso ter `sh` no `PATH` (ex.: Git Bash); sem isso, todas as edições do agente são bloqueadas.
- Se já existir um `.cursor/hooks.json`, ele não é alterado (nem com `--force`); o CLI mostra o trecho a mesclar.

Nova integração = **atualizar esta tabela + README + CHANGELOG**.

---

## Estrutura do projeto gerado

Após `gospecify init`, o projeto alvo contém:

```
<seu-projeto>/
├── .specify/
│   ├── config.toml           # metadados (integração, versão CLI)
│   ├── constitution.md       # princípios do projeto
│   └── specs/
│       └── feature-inicial/
│           ├── spec.md
│           ├── plan.md
│           └── tasks.md
├── .cursor/skills/           # se integração cursor
├── .cursor/rules/gospecify.mdc  # se integração cursor
├── .cursor/hooks.json        # se integração cursor
├── .cursor/hooks/            # se integração cursor
├── .specify/protected-paths  # caminhos que o agente não edita (vazio por padrão)
└── .gitignore
```

---

## Estrutura deste repositório

```
GoSpecify/
├── README.md
├── CHANGELOG.md
├── go.mod
├── cmd/gospecify/            ← entrypoint da CLI
├── internal/
│   ├── cli/                  ← cobra commands
│   ├── domain/               ← regras de negócio
│   └── scaffold/             ← templates embed + writer
│       └── templates/
├── .github/workflows/        ← CI
└── .specify/                 ← dogfooding SDD
```

---

## Documentação do projeto

> **Regra:** nenhuma alteração relevante entra no projeto sem documentação correspondente.

### O que deve ser documentado e onde

| Tipo de alteração | Onde documentar |
|---|---|
| Novo comando, flag ou mudança de comportamento | **README.md** (seção Comandos) + **CHANGELOG.md** |
| Nova integração de IA | **README.md** (Integrações) + **CHANGELOG.md** |
| Mudança de arquitetura ou stack | **CHANGELOG.md** + `.specify/specs/<feature>/plan.md` |
| Nova feature | `.specify/specs/<feature>/spec.md` (+ plan, tasks) |
| Mudança de princípios do projeto | `.specify/constitution.md` + **CHANGELOG.md** |
| Breaking change | **CHANGELOG.md** (seção destacada) + **README.md** |
| Bug corrigido | **CHANGELOG.md** |
| Decisão técnica importante | `.specify/specs/<feature>/plan.md` ou ADR futuro em `docs/adr/` |

### Checklist antes de merge

- [ ] README.md reflete o estado atual para o **usuário final**
- [ ] CHANGELOG.md tem entrada na seção `[Unreleased]` ou nova versão
- [ ] Spec/plan/tasks atualizados se a mudança altera comportamento prometido
- [ ] `--help` do comando alterado está coerente com README
- [ ] Exemplos no README foram testados

### Princípio

O **README.md é a porta de entrada**. Um usuário que nunca abriu o código deve conseguir:

1. Entender o que o projeto faz
2. Instalar e rodar o primeiro comando
3. Saber onde ler sobre SDD, integrações e contribuição
4. Consultar o CHANGELOG para saber o que mudou

Documentação técnica profunda fica em `.specify/` (SDD) e, no futuro, em `docs/`. O README **sempre linka** para esses recursos.

---

## Contribuindo

1. Leia [`.specify/constitution.md`](./.specify/constitution.md)
2. Crie ou atualize spec em `.specify/specs/<feature>/`
3. Implemente conforme `plan.md` e `tasks.md`
4. **Atualize README.md e CHANGELOG.md** (obrigatório)
5. Abra PR com descrição clara do que mudou para o usuário

---

## Changelog

Todas as alterações estão em [`CHANGELOG.md`](./CHANGELOG.md), seguindo [Keep a Changelog](https://keepachangelog.com/pt-BR/1.0.0/).

---

## Licença

A definir (sugestão: MIT). Ver arquivo `LICENSE` quando adicionado.

---

## Nome do projeto

| Item | Valor |
|---|---|
| **Nome** | GoSpecify |
| **Comando CLI** | `gospecify` |
| **Módulo Go** | `github.com/gospecify/gospecify` |
| **Binário** | `gospecify` |

CLI nativa em Go para scaffolding SDD, integração com assistentes de IA e fluxo spec → plan → tasks → implementação.
