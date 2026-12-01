package repl

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/chzyer/readline"
	"github.com/v0rtx/lsql/internal/commands"
	"github.com/v0rtx/lsql/internal/config"
	"github.com/v0rtx/lsql/internal/db"
	"github.com/v0rtx/lsql/internal/ui"
)

// REPL gerencia o ciclo de leitura, avaliação e impressão interativa do LSQL.
type REPL struct {
	database *db.Database
	cmdMgr   *commands.Manager
	cfg      *config.Config
	cfgPath  string
	mode     string
	theme    ui.Theme
	out      io.Writer
	readLine commands.LinePromptFunc
}

// New cria uma nova instância do REPL configurada com o banco SQLite e o tema do usuário.
func New(database *db.Database, cfg *config.Config, cfgPath string, out io.Writer) *REPL {
	if out == nil {
		out = os.Stdout
	}
	themeName := config.DefaultTheme
	if cfg != nil && cfg.Theme != "" {
		themeName = cfg.Theme
	}
	mode, err := database.GetSchemaMode()
	if err != nil || mode == "" {
		mode = "default"
	}

	return &REPL{
		database: database,
		cmdMgr:   commands.NewManager(database),
		cfg:      cfg,
		cfgPath:  cfgPath,
		mode:     mode,
		theme:    ui.GetTheme(themeName),
		out:      out,
	}
}

// Run inicia o loop interativo no terminal (usando readline se for TTY, ou RunWithReader caso seja pipe/teste).
func (r *REPL) Run() error {
	if !readline.IsTerminal(int(os.Stdin.Fd())) {
		return r.RunWithReader(os.Stdin)
	}

	ui.PrintBanner(r.out, r.theme, db.CurrentVersion, r.database.Path(), r.mode)

	histFile := ""
	if cfgDir, err := config.ConfigDir(); err == nil {
		_ = os.MkdirAll(cfgDir, 0o755)
		histFile = filepath.Join(cfgDir, "history.tmp")
	}

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          r.mainPrompt(),
		HistoryFile:     histFile,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return r.RunWithReader(os.Stdin)
	}
	defer rl.Close()

	r.readLine = func(prompt string, defaultVal string) (string, error) {
		defer rl.SetPrompt(r.mainPrompt())
		rl.SetPrompt(prompt)
		if defaultVal != "" {
			return rl.ReadlineWithDefault(defaultVal)
		}
		return rl.Readline()
	}

	var buffer []string

	for {
		if len(buffer) == 0 {
			rl.SetPrompt(r.mainPrompt())
		} else {
			rl.SetPrompt(r.contPrompt(len(buffer) + 1))
		}

		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			if len(buffer) > 0 {
				buffer = nil
				fmt.Fprintln(r.out, r.theme.Warning.Render("[WARN] Entrada multi-linha descartada."))
				continue
			}
			fmt.Fprintln(r.out, r.theme.Dim.Render("(Digite 'exit' ou pressione Ctrl+D para sair)"))
			continue
		}
		if err == io.EOF {
			fmt.Fprintln(r.out, r.theme.Dim.Render("Encerrando sessão LSQL. Até logo!"))
			return nil
		}
		if err != nil {
			return err
		}

		shouldExit := r.processLine(line, &buffer)
		if shouldExit {
			return nil
		}
	}
}

// RunWithReader executa o REPL lendo comandos de qualquer io.Reader (ideal para testes ou redirecionamento).
func (r *REPL) RunWithReader(in io.Reader) error {
	ui.PrintBanner(r.out, r.theme, db.CurrentVersion, r.database.Path(), r.mode)

	scanner := bufio.NewScanner(in)
	r.readLine = func(prompt string, defaultVal string) (string, error) {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", err
			}
			return defaultVal, io.EOF
		}
		text := scanner.Text()
		if strings.TrimSpace(text) == "" && defaultVal != "" {
			return defaultVal, nil
		}
		return text, nil
	}

	var buffer []string

	for scanner.Scan() {
		line := scanner.Text()
		if shouldExit := r.processLine(line, &buffer); shouldExit {
			return nil
		}
	}

	// Se sobrou uma query sem ';' antes do EOF, tenta executá-la
	if len(buffer) > 0 {
		fullQuery := strings.TrimSpace(strings.Join(buffer, "\n"))
		if fullQuery != "" {
			r.executeSQL(fullQuery)
		}
	}

	return scanner.Err()
}

func (r *REPL) processLine(line string, buffer *[]string) bool {
	trimmed := strings.TrimSpace(line)

	// Linha em branco ou comentário puro fora de um bloco multi-linha
	if len(*buffer) == 0 {
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			return false
		}
		if handled, shouldExit := r.handleBuiltin(trimmed); handled {
			return shouldExit
		}
	} else {
		// Permite cancelar um comando multi-linha digitando .cancel ou \c
		if trimmed == ".cancel" || trimmed == `\c` {
			*buffer = nil
			fmt.Fprintln(r.out, r.theme.Warning.Render("[WARN] Query multi-linha cancelada."))
			return false
		}
	}

	*buffer = append(*buffer, line)
	joined := strings.Join(*buffer, "\n")

	if statementComplete(joined) {
		*buffer = nil
		r.executeSQL(joined)
	}

	return false
}

func (r *REPL) executeSQL(query string) {
	res, err := r.database.Execute(query)
	if err != nil {
		fmt.Fprintln(r.out, r.theme.Error.Render(fmt.Sprintf("[ERR] %v", err)))
		return
	}
	r.renderQueryResult(res)
}

func (r *REPL) renderQueryResult(res *db.QueryResult) {
	if res.IsQuery {
		if len(res.Rows) == 0 {
			fmt.Fprintln(r.out, r.theme.Dim.Render(fmt.Sprintf("[OK] 0 rows returned (%.4fs)", res.Duration.Seconds())))
			return
		}
		ui.RenderTable(r.out, r.theme, res.Columns, res.Rows)
		rowLabel := "rows"
		if len(res.Rows) == 1 {
			rowLabel = "row"
		}
		fmt.Fprintln(r.out, r.theme.Success.Render(
			fmt.Sprintf("[OK] %d %s returned (%.4fs)", len(res.Rows), rowLabel, res.Duration.Seconds()),
		))
		return
	}

	fmt.Fprintln(r.out, r.theme.Success.Render(
		fmt.Sprintf("[OK] Query executed | %d rows affected (%.4fs)", res.RowsAffected, res.Duration.Seconds()),
	))
}

func (r *REPL) mainPrompt() string {
	return r.theme.Prompt.Render("lsql> ")
}

func (r *REPL) contPrompt(lineNum int) string {
	return r.theme.Dim.Render(fmt.Sprintf("%3d-> ", lineNum))
}

// statementComplete verifica se o texto acumulado termina com ';' fora de aspas simples ou duplas.
func statementComplete(sqlText string) bool {
	inSingle := false
	inDouble := false
	lastNonSpace := rune(0)

	for _, ch := range sqlText {
		switch ch {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		}
		if !inSingle && !inDouble && !strings.ContainsRune(" \t\r\n", ch) {
			lastNonSpace = ch
		}
	}

	return !inSingle && !inDouble && lastNonSpace == ';'
}
