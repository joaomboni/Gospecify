# Feature: Idioma (i18n da CLI)

> **Slug:** `feature-idioma`  
> **Fase SDD:** Specify (o quê e por quê — sem decisões técnicas)  
> **Referência:** constitution em `.specify/constitution.md` (seção 6 — CLI UX)

---

## 1. Contexto e problema

Hoje todas as mensagens da CLI GoSpecify estão em **inglês** (erros, sucesso do `init`, prompts interativos). Usuários cujo idioma nativo é português ou espanhol precisam interpretar mensagens em outro idioma, o que reduz acessibilidade e aumenta erros de uso.

A feature **`feature-criacaoDoProjeto`** definiu inglês como default na v1 (Q2). Esta feature **expande** o suporte para três idiomas, mantendo inglês como padrão quando nenhuma preferência é informada.

---

## 2. Personas

| Persona | Descrição | Necessidade principal |
|---|---|---|
| **Dev lusófono** | Usa Fedora/Linux no dia a dia, prefere português | Ler erros e instruções do `init` no idioma nativo |
| **Dev hispanohablante** | Equipe na América Latina / Espanha | CLI em espanhol sem traduzir mentalmente |
| **Dev em CI** | Pipelines automatizados | Fixar idioma via flag (`--lang en`) para saída previsível |
| **Dev internacional** | Contribui no GitHub | Default em inglês; opt-in para pt/es |

---

## 3. Objetivo da feature

Permitir que o usuário **escolha e persista** o idioma da CLI GoSpecify entre **inglês**, **espanhol** e **português**, de forma que:

1. Mensagens voltadas ao usuário (erros, sucesso, prompts) apareçam no idioma escolhido
2. A preferência possa ser definida por **flag** (sessão) ou **configuração global** (persistente)
3. O idioma padrão continue sendo **inglês** quando nada for configurado

---

## 4. User stories

### US-01 — Flag de idioma por comando

**Como** usuário,  
**quero** passar `--lang pt` em qualquer comando,  
**para** ver as mensagens da CLI em português naquela execução.

### US-01b — Idioma no init interativo

**Como** usuário,  
**quero** que o `gospecify init` pergunte qual idioma usar (como pergunta a integração de IA),  
**para** ver todo o fluxo interativo no meu idioma nativo.

### US-02 — Persistir idioma preferido

**Como** usuário,  
**quero** salvar meu idioma preferido na configuração global da CLI,  
**para** não precisar informar `--lang` a cada comando.

### US-03 — Consultar idioma atual

**Como** usuário,  
**quero** ver qual idioma está ativo,  
**para** confirmar minha configuração.

### US-04 — Idioma em modo não-interativo

**Como** pipeline de CI,  
**quero** usar `--lang en` explicitamente,  
**para** garantir saída estável e em inglês nos logs.

### US-05 — Fallback seguro

**Como** usuário,  
**quero** que um idioma inválido seja rejeitado com mensagem clara,  
**para** não ficar com comportamento imprevisível.

---

## 5. Critérios de aceite

> A feature está pronta quando todos os itens abaixo forem verificáveis.

### Idiomas suportados

- [ ] **CA-01** — Idiomas suportados na v1: **inglês**, **espanhol**, **português**
- [ ] **CA-02** — Idioma **default** é **inglês** quando não há flag nem config salva

### Seleção de idioma

- [ ] **CA-03** — Flag global `--lang <code>` aceita códigos válidos (ver regras de negócio)
- [ ] **CA-03b** — Modo interativo do `init` (sem `--lang`) exibe prompt para escolher idioma, igual ao prompt de integração
- [ ] **CA-04** — `--lang` na linha de comando tem **prioridade** sobre config persistente e sobre prompt interativo
- [ ] **CA-05** — Subcomando `gospecify lang set <code>` persiste idioma na config global do usuário
- [ ] **CA-06** — Subcomando `gospecify lang show` exibe idioma ativo e origem (flag / config / default)
- [ ] **CA-07** — Código de idioma inválido retorna erro de uso (exit 1) com mensagem acionável

### Mensagens traduzidas (escopo v1)

- [ ] **CA-08** — Mensagens de **erro** da CLI traduzidas nos 3 idiomas
- [ ] **CA-09** — Mensagem de **sucesso** do `init` traduzida nos 3 idiomas
- [ ] **CA-10** — Prompt **interativo** de seleção de integração traduzido nos 3 idiomas
- [ ] **CA-11** — Saída de `gospecify integration list` traduzida nos 3 idiomas (cabeçalhos/labels se houver)

### Persistência

- [ ] **CA-12** — Config global salva em local apropriado por SO (diretório de config do usuário, não `.specify/` do projeto)
- [ ] **CA-13** — Após `lang set pt`, novo comando sem `--lang` usa português

### Qualidade

- [ ] **CA-14** — Testes automatizados cobrem resolução de idioma e mensagens-chave em en/es/pt
- [ ] **CA-15** — README e CHANGELOG documentam `--lang` e `lang set|show`

---

## 6. Regras de negócio

| ID | Regra |
|---|---|
| **RN-01** | Códigos de idioma na v1: `en` (inglês), `es` (espanhol), `pt` (português) |
| **RN-02** | Ordem de resolução: `--lang` → config global do usuário → default `en` |
| **RN-03** | Idioma da CLI é **preferência do usuário**, não do projeto; **não** salvar em `.specify/config.toml` |
| **RN-04** | Mensagens traduzidas **não** incluem dados sensíveis (paths home completos, tokens) |
| **RN-05** | Se uma chave de tradução faltar no idioma escolhido, fallback para inglês |
| **RN-06** | `--help` gerado automaticamente pelo cobra permanece em inglês na v1 (fora de escopo) |

---

## 7. Casos de borda

| Cenário | Comportamento esperado |
|---|---|
| `--lang pt-BR` | Rejeitar ou normalizar para `pt` (decidir no plan; sugestão: aceitar `pt` e `pt-BR` → `pt`) |
| `--lang xx` | Erro: idioma não suportado; listar opções válidas |
| Config corrompida / idioma inválido no arquivo | Ignorar valor inválido; usar default `en`; `lang show` indica problema |
| `lang set` sem argumento | Erro de uso com instrução |
| CI sem TTY + `--lang es` | Mensagens em espanhol; sem prompt interativo |

---

## 8. Fora de escopo

Esta feature **não inclui**:

- Traduzir `--help` / documentação automática do cobra
- Mais de 3 idiomas na v1
- Tradução de mensagens de bibliotecas de terceiros (survey/cobra internals)
- Detecção automática de locale do sistema operacional (pode ser feature futura)
- Idioma por projeto (`.specify/config.toml`)

---

## 9. Métricas de sucesso

| Métrica | Meta |
|---|---|
| Cobertura de mensagens user-facing v1 | 100% dos fluxos `init`, erros comuns, `integration list`, `lang` |
| Fallback para inglês | Sempre que tradução ausente |
| Regressão em testes existentes | 0 falhas após implementação |

---

## 10. Definições

| Termo | Significado |
|---|---|
| **Config global** | Preferências do usuário para a CLI, independente de projeto |
| **Flag `--lang`** | Override de idioma para uma única execução |
| **Mensagem user-facing** | Texto escrito para o usuário final (não logs debug) |

---

## 11. Decisões fechadas (para o plan)

- [x] **D1** — Default: **inglês** (`en`)
- [x] **D2** — Persistência: **config global do usuário**, não `.specify/`
- [x] **D3** — Interface: **`--lang`** (flag) + **`gospecify lang set|show`** (subcomando)

---

## 12. Handoff

1. **plan.md** define pacotes Go, arquivos de locale e integração com CLI existente
2. **tasks.md** decompõe implementação e testes
3. Implementação só inicia após CA-01 a CA-15 endereçados pelas tasks
