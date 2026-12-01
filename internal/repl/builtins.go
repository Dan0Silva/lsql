package repl

import (
	"fmt"
	"strings"

	"github.com/v0rtx/lsql/internal/commands"
	"github.com/v0rtx/lsql/internal/config"
	"github.com/v0rtx/lsql/internal/db"
	"github.com/v0rtx/lsql/internal/ui"
)

// handleBuiltin verifica se a linha digitada (quando o buffer multi-linha está vazio)
// é um comando interno do LSQL ou um comando customizado salvo em `_lsql_commands`.
// Retorna (handled=true, shouldExit=true/false).
func (r *REPL) handleBuiltin(line string) (bool, bool) {
	trimmed := strings.TrimSpace(line)
	// Remove eventual ';' final para comandos simples como "exit;" ou "get-balance 01/11/2026 01/12/2026;"
	clean := strings.TrimSpace(strings.TrimSuffix(trimmed, ";"))
	if clean == "" {
		return false, false
	}

	tokens, err := commands.ParseCLITokens(clean)
	if err != nil {
		// Se não for comando interno nem comando customizado conhecido, deixa o parser SQL tratar aspas multi-linha
		firstWord := strings.ToLower(strings.Fields(clean)[0])
		if r.isBuiltinOrCustomCommand(firstWord) {
			fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
			return true, false
		}
		return false, false
	}
	if len(tokens) == 0 {
		return false, false
	}

	cmd := strings.ToLower(tokens[0])
	args := tokens[1:]

	switch cmd {
	case "exit", "quit", ".exit", ".quit", `\q`:
		fmt.Fprintln(r.out, r.theme.Dim.Render("Encerrando sessão LSQL. Até logo!"))
		return true, true

	case "help", ".help", `\?`:
		r.printHelp()
		return true, false

	case "clear", "cls", ".clear":
		fmt.Fprint(r.out, "\033[H\033[2J")
		ui.PrintBanner(r.out, r.theme, db.CurrentVersion, r.database.Path(), r.mode)
		return true, false

	case "tables", ".tables", `\dt`:
		r.handleTables()
		return true, false

	case "schema", ".schema":
		r.handleSchema(args)
		return true, false

	case "status", ".status":
		r.handleStatus()
		return true, false

	case "theme", ".theme":
		r.handleTheme(args)
		return true, false

	case "add-command":
		r.handleAddCommand(args)
		return true, false

	case "edit-command":
		r.handleEditCommand(args)
		return true, false

	case "rm-command":
		r.handleRemoveCommand(args)
		return true, false

	case "list-commands", "commands":
		r.handleListCommands(args)
		return true, false

	default:
		// Verifica se o primeiro token corresponde a um comando customizado salvo em `_lsql_commands`
		customCmd, err := r.cmdMgr.Get(cmd)
		if err != nil {
			fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
			return true, false
		}
		if customCmd != nil {
			res, execErr := r.cmdMgr.Execute(cmd, args)
			if execErr != nil {
				fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", execErr)))
				return true, false
			}
			r.renderQueryResult(res)
			return true, false
		}
		return false, false
	}
}

func (r *REPL) isBuiltinOrCustomCommand(name string) bool {
	switch name {
	case "exit", "quit", "help", "clear", "cls", "tables", "schema", "status", "theme",
		"add-command", "edit-command", "rm-command", "list-commands", "commands":
		return true
	}
	cmd, err := r.cmdMgr.Get(name)
	return err == nil && cmd != nil
}

func (r *REPL) printHelp() {
	cols := []string{"Comando", "Descrição"}
	rows := [][]string{
		{"<SQL>;", "Executa qualquer comando SQLite (SELECT, INSERT, CREATE, PRAGMA...). Multi-linha até ';'"},
		{"<cmd> [arg1 arg2...]", "Executa um comando customizado passando parâmetros na ordem (? ou $1, $2)"},
		{"add-command [nome]", "Cria um novo comando customizado (suporta '?' e '$1, $2' + datas dd/mm/yyyy)"},
		{"edit-command <nome>", "Edita um comando customizado no REPL (ou 'edit-command <nome> --editor' no $EDITOR)"},
		{"rm-command <nome>", "Exclui um comando customizado salvo"},
		{"list-commands [nome]", "Lista todos os comandos customizados (ou exibe a query completa de um comando)"},
		{"tables", "Lista todas as tabelas financeiras do banco (oculta metadados internos)"},
		{"schema [tabela]", "Exibe a estrutura DDL (CREATE TABLE) de uma tabela ou de todo o banco"},
		{"status", "Exibe informações do arquivo SQLite ativo, modelo (default/blank) e tema"},
		{"theme [nome]", "Altera a paleta retrô: amber, green, ibm-blue, mono"},
		{"clear", "Limpa a tela do terminal e redesenha o cabeçalho retrô"},
		{"help", "Exibe este quadro de ajuda"},
		{"exit / quit", "Fecha a conexão SQLite com segurança e sai do programa"},
	}
	fmt.Fprintln(r.out)
	ui.RenderTable(r.out, r.theme, cols, rows)
	fmt.Fprintln(r.out)
}

func (r *REPL) handleAddCommand(args []string) {
	if r.readLine == nil {
		fmt.Fprintln(r.out, r.theme.Error.Render("[ERR] Entrada interativa indisponível."))
		return
	}

	var (
		name      string
		useEditor bool
	)
	for _, a := range args {
		if a == "--editor" || a == "-e" {
			useEditor = true
		} else if name == "" {
			name = a
		}
	}

	fmt.Fprintln(r.out, r.theme.Header.Render("┌── NOVO COMANDO CUSTOMIZADO ──────────────────────────────────────────┐"))

	if name == "" {
		inputName, err := r.readLine(r.theme.Prompt.Render("  Nome do comando (ex: get-balance): "), "")
		if err != nil {
			fmt.Fprintln(r.out, r.theme.Warning.Render("[WARN] Criação de comando cancelada."))
			return
		}
		name = strings.TrimSpace(inputName)
	}
	name = strings.ToLower(strings.TrimSpace(name))

	if err := commands.ValidateName(name); err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}

	existing, err := r.cmdMgr.Get(name)
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}
	if existing != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] O comando %q já existe. Use 'edit-command %s'.", name, name)))
		return
	}

	desc, err := r.readLine(r.theme.Prompt.Render("  Descrição (opcional): "), "")
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Warning.Render("[WARN] Criação de comando cancelada."))
		return
	}

	var query string
	if useEditor {
		query, err = commands.OpenExternalEditor("")
	} else {
		query, err = commands.CaptureMultilineQuery(r.out, r.theme, r.readLine)
	}
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Warning.Render(fmt.Sprintf("[WARN] %v", err)))
		return
	}

	if err := r.cmdMgr.Add(name, query, desc); err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}

	paramCount := commands.AnalyzePlaceholders(query)
	fmt.Fprintln(r.out, r.theme.Success.Render(
		fmt.Sprintf("[OK] Comando '%s' salvo com sucesso (%d parâmetro(s) detectado(s)).", name, paramCount),
	))
}

func (r *REPL) handleEditCommand(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(r.out, r.theme.Warning.Render("[USO] edit-command <nome-do-comando> [--editor]"))
		return
	}

	var (
		name      string
		useEditor bool
	)
	for _, a := range args {
		if a == "--editor" || a == "-e" {
			useEditor = true
		} else if name == "" {
			name = strings.ToLower(strings.TrimSpace(a))
		}
	}

	cmd, err := r.cmdMgr.Get(name)
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}
	if cmd == nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] Comando %q não encontrado.", name)))
		return
	}

	commands.PrintCommandPreview(r.out, r.theme, cmd)

	if !useEditor {
		modeChoice, err := r.readLine(
			r.theme.Prompt.Render("  Descrição (ENTER para manter atual ou digite nova): "),
			cmd.Description,
		)
		if err != nil {
			fmt.Fprintln(r.out, r.theme.Warning.Render("[WARN] Edição cancelada."))
			return
		}
		if strings.TrimSpace(modeChoice) != "" {
			cmd.Description = strings.TrimSpace(modeChoice)
		}
	}

	var newQuery string
	if useEditor {
		newQuery, err = commands.OpenExternalEditor(cmd.Query)
	} else {
		fmt.Fprintln(r.out, r.theme.Dim.Render("  (Dica: você também pode usar 'edit-command "+name+" --editor' para abrir no $EDITOR)"))
		newQuery, err = commands.CaptureMultilineQuery(r.out, r.theme, r.readLine)
	}
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Warning.Render(fmt.Sprintf("[WARN] %v", err)))
		return
	}

	if err := r.cmdMgr.Update(name, newQuery, cmd.Description); err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}

	paramCount := commands.AnalyzePlaceholders(newQuery)
	fmt.Fprintln(r.out, r.theme.Success.Render(
		fmt.Sprintf("[OK] Comando '%s' atualizado com sucesso (%d parâmetro(s)).", name, paramCount),
	))
}

func (r *REPL) handleRemoveCommand(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(r.out, r.theme.Warning.Render("[USO] rm-command <nome-do-comando> [--force]"))
		return
	}

	var (
		name  string
		force bool
	)
	for _, a := range args {
		if a == "--force" || a == "-f" || a == "-y" {
			force = true
		} else if name == "" {
			name = strings.ToLower(strings.TrimSpace(a))
		}
	}

	cmd, err := r.cmdMgr.Get(name)
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}
	if cmd == nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] Comando %q não encontrado.", name)))
		return
	}

	if !force && r.readLine != nil {
		ans, err := r.readLine(
			r.theme.Warning.Render(fmt.Sprintf("  Confirmar exclusão do comando '%s'? [y/N]: ", name)),
			"n",
		)
		if err != nil {
			fmt.Fprintln(r.out, r.theme.Dim.Render("  Exclusão cancelada."))
			return
		}
		v := strings.ToLower(strings.TrimSpace(ans))
		if v != "y" && v != "yes" && v != "s" && v != "sim" {
			fmt.Fprintln(r.out, r.theme.Dim.Render("  Exclusão cancelada."))
			return
		}
	}

	if err := r.cmdMgr.Remove(name); err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}

	fmt.Fprintln(r.out, r.theme.Success.Render(fmt.Sprintf("[OK] Comando '%s' removido.", name)))
}

func (r *REPL) handleListCommands(args []string) {
	// Se passou o nome de um comando específico (ex: list-commands get-balance), mostra a query completa
	if len(args) > 0 {
		cmd, err := r.cmdMgr.Get(args[0])
		if err != nil {
			fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
			return
		}
		if cmd == nil {
			fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] Comando %q não encontrado.", args[0])))
			return
		}
		commands.PrintCommandPreview(r.out, r.theme, cmd)
		return
	}

	list, err := r.cmdMgr.List()
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}
	if len(list) == 0 {
		fmt.Fprintln(r.out, r.theme.Warning.Render("[INFO] Nenhum comando customizado cadastrado. Use 'add-command <nome>' para criar."))
		return
	}

	cols := []string{"Comando", "Parâmetros", "Descrição", "Atualizado em"}
	rows := make([][]string, 0, len(list))
	for _, c := range list {
		desc := c.Description
		if desc == "" {
			desc = "-"
		}
		rows = append(rows, []string{
			c.Name,
			fmt.Sprintf("%d", c.ParamCount),
			desc,
			c.UpdatedAt,
		})
	}
	ui.RenderTable(r.out, r.theme, cols, rows)
}

func (r *REPL) handleTables() {
	res, err := r.database.ListUserTables()
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}
	if len(res.Rows) == 0 {
		fmt.Fprintln(r.out, r.theme.Warning.Render("[INFO] Nenhuma tabela de usuário encontrada neste banco."))
		return
	}
	ui.RenderTable(r.out, r.theme, res.Columns, res.Rows)
}

func (r *REPL) handleSchema(args []string) {
	var (
		res *db.QueryResult
		err error
	)
	if len(args) > 0 {
		res, err = r.database.Execute(
			`SELECT name AS "Objeto", sql AS "DDL" FROM sqlite_master WHERE name = ? AND sql IS NOT NULL;`,
			args[0],
		)
	} else {
		res, err = r.database.Execute(
			`SELECT name AS "Objeto", sql AS "DDL" FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' AND name NOT LIKE '_lsql_%' AND sql IS NOT NULL ORDER BY name;`,
		)
	}
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}
	if len(res.Rows) == 0 {
		fmt.Fprintln(r.out, r.theme.Warning.Render("[INFO] Nenhum schema encontrado."))
		return
	}
	ui.RenderTable(r.out, r.theme, res.Columns, res.Rows)
}

func (r *REPL) handleStatus() {
	createdAt, _ := r.database.GetMeta(db.MetaKeyCreatedAt)
	cmdList, _ := r.cmdMgr.List()
	cols := []string{"Propriedade", "Valor"}
	rows := [][]string{
		{"Versão do LSQL", "v" + db.CurrentVersion},
		{"Arquivo SQLite", r.database.Path()},
		{"Modelo do Banco", strings.ToUpper(r.mode)},
		{"Comandos Salvos", fmt.Sprintf("%d", len(cmdList))},
		{"Criado em (UTC)", createdAt},
		{"Tema Visual", r.theme.Name},
	}
	ui.RenderTable(r.out, r.theme, cols, rows)
}

func (r *REPL) handleTheme(args []string) {
	if len(args) == 0 {
		fmt.Fprintf(r.out, "%s %s (Disponíveis: %s)\n",
			r.theme.Primary.Render("[THEME] Tema atual:"),
			r.theme.Header.Render(r.theme.Name),
			strings.Join(ui.AvailableThemes(), ", "),
		)
		return
	}

	requested := strings.ToLower(strings.TrimSpace(args[0]))
	valid := false
	for _, t := range ui.AvailableThemes() {
		if requested == t {
			valid = true
			break
		}
	}
	if !valid {
		fmt.Fprintf(r.out, "%s Tema %q desconhecido. Opções: %s\n",
			r.theme.Warning.Render("[WARN]"),
			requested,
			strings.Join(ui.AvailableThemes(), ", "),
		)
		return
	}

	r.theme = ui.GetTheme(requested)
	if r.cfg != nil {
		r.cfg.Theme = r.theme.Name
		_ = config.Save(r.cfg, r.cfgPath)
	}
	fmt.Fprintln(r.out, r.theme.Success.Render(fmt.Sprintf("[OK] Tema alterado para '%s'.", r.theme.Name)))
}
