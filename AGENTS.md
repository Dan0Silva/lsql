# AGENTS.md — Guia de Contexto para Agentes de IA

Este documento contém a visão geral, princípios, arquitetura e roadmap do projeto **LSQL (Ledger Structured Query Language)** para orientar qualquer agente de IA que trabalhe neste repositório.

## 1. Visão do Projeto

O **LSQL** é uma ferramenta CLI interativa (estilo REPL, similar ao `mysql-cli` ou `psql`) para controle financeiro pessoal, com estética retrô inspirada em sistemas financeiros clássicos (COBOL, Turbo Pascal, C / mainframes anos 80/90) aliada à usabilidade moderna.

### Pilares Principais
1. **Motor SQLite Puro**: Funciona com sintaxe SQLite e um banco `.db` real por baixo dos panos.
2. **Setup de 1ª Execução (Wizard)**:
   - Pergunta onde salvar o banco e qual o nome (padrão pré-preenchido: `/home/$USER/Documents/lsql.db`).
   - Permite escolher entre dois modelos iniciais:
     - `blank`: Banco SQLite limpo (apenas com as tabelas de metadados internos ocultos do LSQL).
     - `default`: Banco já pré-configurado com as tabelas financeiras padrão do LSQL (habilitando o módulo de relatórios).
3. **Experiência de Terminal Clássica (Retro CLI)**:
   - Fluxo REPL linear (`lsql>`), cabeçalho/banner retrô, tabelas Box-Drawing (`┌─┬─┐`, `╔═╦═╗`) e paletas temáticas (Âmbar, Verde Fósforo, Azul IBM).
4. **Comandos Customizados (Core Feature)**:
   - Permite incluir (`add-command`), editar (`edit-command`), listar (`list-commands`), excluir (`rm-command`) e executar comandos que encapsulam queries multi-linha.
   - Armazenados dentro do próprio arquivo SQLite na tabela oculta `_lsql_commands`.
   - Suporte a parâmetros por ordem de aparição (`?`) e numerados (`$1`, `$2`), além de tratamento amigável para datas no formato `dd/mm/yyyy`.
5. **Relatórios Visuais no Terminal (`report`)**:
   - Disponível exclusivamente para bancos criados com o modelo `default`.
   - Gera resumo do mês atual com gráficos de colunas/barras e proporção (estilo pizza/composição) em ASCII/Unicode.
6. **Portabilidade Máxima (Zero Dependências C)**:
   - Compilado em Go puro (`CGO_ENABLED=0`), permitindo baixar, buildar e rodar sem precisar de `gcc` ou bibliotecas externas no sistema.

## 2. Stack Tecnológica & Arquitetura

- **Linguagem**: Go (Golang)
- **Driver SQLite**: `modernc.org/sqlite` (100% Pure Go, sem CGO)
- **REPL & Input**: `github.com/chzyer/readline` (histórico, edição de linha e prompt multi-linha)
- **Estilização & UI**: `github.com/charmbracelet/lipgloss` + formatador Box-Drawing próprio

### Estrutura de Diretórios
```text
lsql/
├── cmd/lsql/main.go             # Entrypoint: carrega config, roda wizard se 1ª vez, inicia REPL
├── internal/
│   ├── config/                  # Gerencia ~/.config/lsql/config.json
│   ├── wizard/                  # Wizard interativo de 1ª execução (caminho default e modo blank/default)
│   ├── db/                      # Conexão SQLite, _lsql_meta, _lsql_commands e default_schema
│   ├── repl/                    # Loop principal (lsql>), leitura multi-linha e builtins
│   ├── commands/                # CRUD e parser de comandos customizados (? e $1, $2)
│   ├── report/                  # Gerador de relatórios e gráficos ASCII (apenas modo default)
│   └── ui/                      # Temas retrô, banner e renderizador de tabelas ASCII
├── Makefile
├── go.mod
└── README.md
```

## 3. Roadmap e Estado Atual

- [x] **v0.1 — Fundação, Wizard de 1ª Execução e Conexão SQLite** *(CONCLUÍDA)*
  - [x] Task 1.1: Setup do módulo Go (`go.mod`), `Makefile` e dependências Pure Go.
  - [x] Task 1.2: Gerenciamento de configuração (`internal/config`).
  - [x] Task 1.3: Wizard retrô de 1ª execução (`internal/wizard`).
  - [x] Task 1.4: Inicialização do SQLite e tabelas internas (`_lsql_meta`, `_lsql_commands`).
- [x] **v0.2 — O REPL Retrô e Execução de SQLite Puro** *(CONCLUÍDA)*
  - [x] Task 2.1: Formatador de tabelas Box-Drawing (`internal/ui/table.go`), Banner retrô (`internal/ui/banner.go`) e Temas (`internal/ui/theme.go`).
  - [x] Task 2.2: Executor dinâmico de queries SQLite (`internal/db/sqlite.go`) diferenciando leitura e escrita.
  - [x] Task 2.3: Loop principal do REPL multi-linha (`internal/repl/repl.go`) e comandos internos (`internal/repl/builtins.go`).
- [x] **v0.3 — Motor de Comandos Customizados (`add-command`, `edit-command`, `rm-command`, parser `?` e `$1`)** *(CONCLUÍDA)*
  - [x] Task 3.1: CRUD de comandos customizados (`internal/commands/manager.go`) persistindo em `_lsql_commands`.
  - [x] Task 3.2: Editor multi-linha integrado no REPL e suporte opcional a `$EDITOR` externo (`internal/commands/editor.go`).
  - [x] Task 3.3: Parser posicional (`?`) e numerado (`$1, $2`), tokenizer de CLI e funções SQLite `iso_date`/`br_date` para datas `dd/mm/yyyy` (`internal/commands/parser.go`).
- [ ] **v0.4 — Modelo Financeiro `default` e Módulo de Relatórios (`report` com gráficos)**
- [ ] **v1.0 — Polimento, Testes e Documentação Final**

## 4. Diretrizes para Agentes de IA

- **Desenvolvimento Passo a Passo com Check-in**: Avance uma etapa/versão por vez, valide a compilação e os testes, e faça check-in com o usuário antes de avançar para a próxima etapa.
- **Evolução deste Documento**: Atualize o checklist acima conforme cada Task e Marco forem concluídos.
