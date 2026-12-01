<div align="center">

```text
╔════════════════════════════════════════════════════════════════════════╗
║                                                                        ║
║   ██╗      ███████╗  ██████╗  ██╗                                      ║
║   ██║      ██╔════╝ ██╔═══██╗ ██║        LEDGER STRUCTURED             ║
║   ██║      ███████╗ ██║   ██║ ██║        QUERY LANGUAGE                ║
║   ██║      ╚════██║ ██║▄▄ ██║ ██║        ──────────────────────────    ║
║   ███████╗ ███████║ ╚██████╔╝ ███████╗   v0.3.0 // PURE SQLITE CLI     ║
║   ╚══════╝ ╚══════╝  ╚══▀▀═╝  ╚══════╝                                 ║
║                                                                        ║
╠════════════════════════════════════════════════════════════════════════╣
║    PERSONAL FINANCIAL TERMINAL  •  ZERO CGO  •  RETRO MAINFRAME CLI    ║
╚════════════════════════════════════════════════════════════════════════╝
```

**Controle financeiro pessoal no terminal — motor SQLite puro com estética retrô de mainframe.**

![Version](https://img.shields.io/badge/versão-v0.3.0-FFB000?style=flat-square&labelColor=1E1E1E)
![Go](https://img.shields.io/badge/Go-Pure%20Go%20(CGO__ENABLED%3D0)-00ADD8?style=flat-square&logo=go&logoColor=white&labelColor=1E1E1E)
![SQLite](https://img.shields.io/badge/SQLite-modernc.org%2Fsqlite-33FF33?style=flat-square&logo=sqlite&logoColor=white&labelColor=1E1E1E)
![Status](https://img.shields.io/badge/status-em%20desenvolvimento-FF8800?style=flat-square&labelColor=1E1E1E)

<br/>

[Sobre](#-sobre-o-lsql) •
[Recursos](#-principais-recursos) •
[Instalação](#-como-começar) •
[Comandos Customizados](#-o-diferencial-comandos-customizados) •
[Referência CLI](#-comandos-do-repl) •
[Arquitetura](#-arquitetura) •
[Roadmap](#-roadmap)

</div>

---

## 💡 Sobre o LSQL

O **LSQL (Ledger Structured Query Language)** é uma ferramenta CLI interativa (estilo REPL, inspirada em clientes clássicos como `mysql-cli` e `psql`) projetada para controle financeiro pessoal.

Combinando a estética nostálgica de terminais financeiros dos anos 80/90 (COBOL, Turbo Pascal, mainframes) com usabilidade moderna, o LSQL opera sobre um banco **SQLite real (`.db`)** sem nenhuma dependência C — permitindo executar SQL puro, criar **comandos customizados parametrizados** e visualizar resultados em tabelas *Box-Drawing*.

```text
╔════════════════════════════════════════════════════════════════════════╗
║  LSQL — LEDGER STRUCTURED QUERY LANGUAGE                      [v0.3.0] ║
║  PERSONAL FINANCIAL TERMINAL // PURE SQLITE ENGINE        REF: 12/2026 ║
╠════════════════════════════════════════════════════════════════════════╣
║  DB   : ~/Documents/lsql.db                             MODE : DEFAULT ║
║  HINT : Digite 'help' para comandos ou queries SQL finalizadas com ';' ║
╚════════════════════════════════════════════════════════════════════════╝

lsql> balance 01/12/2026 31/12/2026
┌────────────┬────────────────────────┬─────────┬──────────┐
│ Data       │ Descrição              │ Tipo    │    Valor │
├────────────┼────────────────────────┼─────────┼──────────┤
│ 05/12/2026 │ Salário                │ ENTRADA │  5000.00 │
│ 10/12/2026 │ Aluguel                │ SAÍDA   │ -1500.00 │
│ 15/12/2026 │ Transferência Reserva  │ TRANSF  │  -500.00 │
└────────────┴────────────────────────┴─────────┴──────────┘
```

---

## ✨ Principais Recursos

| Recurso | Descrição |
| :--- | :--- |
| **Motor SQLite Puro** | Executa qualquer comando SQLite nativo (`SELECT`, `INSERT`, `UPDATE`, `CREATE TABLE`, `PRAGMA`, etc.) com suporte a entrada multi-linha finalizada por `;`. |
| **Zero Dependências C** | Compilado em Go puro (`CGO_ENABLED=0`) usando `modernc.org/sqlite`. Sem necessidade de `gcc` ou bibliotecas externas no sistema. |
| **Comandos Customizados** | Salve queries longas como comandos reutilizáveis dentro do próprio `.db` (`_lsql_commands`), com suporte a parâmetros `?`, `$1, $2` e datas `dd/mm/yyyy`. |
| **Wizard de 1ª Execução** | Assistente interativo na primeira abertura para definir o local do banco `.db` e escolher entre o modelo `default` ou `blank`. |
| **Estética Retrô & Temas** | Tabelas *Box-Drawing* (`┌─┬─┐`), alinhamento automático de números e 4 paletas clássicas: `amber`, `green`, `ibm-blue` e `mono`. |
| **Relatórios no Terminal** | *(Em breve — v0.4)* Resumos mensais com gráficos ASCII/Unicode diretamente no REPL para bancos criados no modelo `default`. |

---

## 🚀 Como Começar

### Pré-requisitos

- **Go** instalado (sem necessidade de `gcc` ou CGO)
- **Make** *(opcional, apenas para usar os atalhos do `Makefile`)*

### Compilando e Executando

```bash
# 1. Clone o repositório
git clone https://github.com/<seu-usuario>/lsql.git
cd lsql

# 2. Compile e execute usando o Makefile
make run

# Ou compile apenas o binário portátil em ./bin/lsql
make build
./bin/lsql
```

<details>
<summary><b>Sem Make? Compile diretamente com Go</b></summary>

```bash
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/lsql ./cmd/lsql
./bin/lsql
```

</details>

### Executando os Testes

```bash
make test
# ou: CGO_ENABLED=0 go test -v ./...
```

### Flags de Linha de Comando

| Flag | Descrição |
| :--- | :--- |
| `--db <caminho>` | Abre (ou cria) um arquivo SQLite específico sem alterar o padrão salvo. |
| `--config <caminho>` | Usa um arquivo `config.json` alternativo (padrão: `~/.config/lsql/config.json`). |
| `--init` | Força a execução do Wizard de configuração inicial. |

---

## ⚡ O Diferencial: Comandos Customizados

Além de consultas SQLite diretas, o núcleo do **LSQL** é a capacidade de encapsular queries recorrentes em **comandos customizados** — como *stored procedures* simplificadas de terminal, salvas dentro do próprio arquivo `.db` para total portabilidade.

### Recursos do Motor de Comandos
- **Parâmetros flexíveis**: suporte a placeholders posicionais (`?`) e numerados (`$1`, `$2`, reutilizáveis na mesma query).
- **Datas amigáveis (`dd/mm/yyyy`)**: argumentos no formato brasileiro são convertidos automaticamente para ISO (`YYYY-MM-DD`) em filtros cronológicos, além das funções SQL nativas `iso_date(...)` e `br_date(...)`.
- **Editor integrado ou externo**: escreva queries multi-linha direto no REPL ou passe `--editor` (`-e`) para abrir no seu `$EDITOR` favorito (`vim`, `nano`, etc.).

### Exemplo na Prática

```text
lsql> add-command balance
┌── NOVO COMANDO CUSTOMIZADO ──────────────────────────────────────────┐
  Descrição (opcional): Extrato de movimentações por período
  (Digite a query SQL em uma ou mais linhas; finalize com ';' ou 'END')

  sql> SELECT br_date(date) AS Data,
   ..>        description   AS Descrição,
   ..>        type          AS Tipo,
   ..>        amount        AS Valor
   ..> FROM transactions
   ..> WHERE date BETWEEN $1 AND $2
   ..> ORDER BY date ASC;

[OK] Comando 'balance' salvo com sucesso (2 parâmetro(s) detectado(s)).

lsql> balance 01/12/2026 31/12/2026
```

---

## 💻 Comandos do REPL

| Comando | Descrição |
| :--- | :--- |
| `<SQL>;` | Executa qualquer comando SQLite (suporte multi-linha até `;`). |
| `<cmd> [args...]` | Executa um comando customizado salvo passando os parâmetros na ordem. |
| `add-command [nome] [--editor]` | Cria um novo comando customizado no REPL ou via `$EDITOR`. |
| `edit-command <nome> [--editor]` | Edita a descrição e a query de um comando existente. |
| `rm-command <nome> [--force]` | Exclui um comando customizado salvo. |
| `list-commands [nome]` | Lista todos os comandos salvos ou exibe o SQL completo de um comando. |
| `tables` | Lista as tabelas financeiras do banco (oculta metadados internos `_lsql_*`). |
| `schema [tabela]` | Exibe a estrutura DDL (`CREATE TABLE`) de uma tabela ou de todo o banco. |
| `status` | Exibe versão, arquivo `.db` ativo, modelo (`DEFAULT`/`BLANK`), total de comandos e tema. |
| `theme [nome]` | Alterna a paleta retrô (`amber`, `green`, `ibm-blue`, `mono`) e salva na configuração. |
| `clear` | Limpa o terminal e redesenha o banner retrô. |
| `help` | Exibe a tabela completa de ajuda dentro do REPL. |
| `exit` / `quit` | Encerra a conexão SQLite com segurança e sai do LSQL. |

---

## 📐 Arquitetura

### Stack Tecnológica
- **Linguagem**: Go (100% Pure Go — `CGO_ENABLED=0`)
- **Banco de Dados**: [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite)
- **REPL & Histórico**: [`github.com/chzyer/readline`](https://github.com/chzyer/readline)
- **Estilização Terminal**: [`github.com/charmbracelet/lipgloss`](https://github.com/charmbracelet/lipgloss) + renderizador *Box-Drawing* próprio

### Estrutura do Projeto

```text
lsql/
├── cmd/lsql/main.go             # Entrypoint: flags, config, wizard de 1ª execução e REPL
├── internal/
│   ├── config/                  # Gerencia ~/.config/lsql/config.json
│   ├── wizard/                  # Wizard interativo de 1ª execução (caminho e modo blank/default)
│   ├── db/                      # Conexão SQLite, _lsql_meta, _lsql_commands e executor dinâmico
│   ├── repl/                    # Loop REPL multi-linha (lsql>) e comandos internos
│   ├── commands/                # CRUD, editor multi-linha/$EDITOR e parser (? / $1, $2 / datas)
│   └── ui/                      # Temas retrô, banner mainframe e tabelas Box-Drawing
├── default_model.sql            # Rascunho do schema financeiro padrão (v0.4)
├── Makefile                     # Atalhos de build, execução e testes (Pure Go)
├── go.mod
└── README.md
```

---

## 🧭 Roadmap

- [x] **v0.1 — Fundação, Wizard de 1ª Execução e Conexão SQLite**
- [x] **v0.2 — REPL Retrô, Banner, Temas e Execução de SQLite Puro**
- [x] **v0.3 — Motor de Comandos Customizados (`add/edit/rm/list`, `?`, `$1` e datas `dd/mm/yyyy`)**
- [ ] **v0.4 — Modelo Financeiro `default` e Módulo de Relatórios (`report` com gráficos ASCII)**
- [ ] **v1.0 — Polimento, Testes de Integração e Documentação Final**

---

<div align="center">
<sub>Construído em Go puro • Estética de mainframe, simplicidade de SQLite.</sub>
</div>
