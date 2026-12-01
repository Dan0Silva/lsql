package wizard

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/chzyer/readline"
	"github.com/v0rtx/lsql/internal/config"
)

const (
	ModeDefault = "default"
	ModeBlank   = "blank"
)

// Result representa as escolhas feitas pelo usuário no Wizard de 1ª execução.
type Result struct {
	DBPath string
	Mode   string
}

var (
	amberColor = lipgloss.Color("#FFB000")
	dimColor   = lipgloss.Color("#A08040")
	okColor    = lipgloss.Color("#50FA7B")

	titleStyle  = lipgloss.NewStyle().Foreground(amberColor).Bold(true)
	dimStyle    = lipgloss.NewStyle().Foreground(dimColor)
	okStyle     = lipgloss.NewStyle().Foreground(okColor).Bold(true)
	promptStyle = lipgloss.NewStyle().Foreground(amberColor).Bold(true)
)

// RunInteractive executa o Wizard no terminal real do usuário, com o caminho padrão
// pré-preenchido no buffer do readline para edição direta ou confirmação com ENTER.
// Se stdin não for um terminal interativo (ex: pipe/redirecionamento), usa RunWithIO automaticamente.
func RunInteractive() (*Result, error) {
	defaultPath := config.DefaultDBPath()
	if !readline.IsTerminal(int(os.Stdin.Fd())) {
		return RunWithIO(os.Stdin, os.Stdout, defaultPath)
	}
	printWizardBanner(os.Stdout)

	dbPath, err := promptPathWithReadline(defaultPath)
	if err != nil {
		return nil, err
	}

	mode, err := promptModeWithReadline()
	if err != nil {
		return nil, err
	}

	printWizardSummary(os.Stdout, dbPath, mode)

	return &Result{
		DBPath: dbPath,
		Mode:   mode,
	}, nil
}

// RunWithIO executa o fluxo do Wizard usando leitores/escritores genéricos (ideal para testes automatizados ou pipes).
func RunWithIO(in io.Reader, out io.Writer, defaultPath string) (*Result, error) {
	if defaultPath == "" {
		defaultPath = config.DefaultDBPath()
	}
	printWizardBanner(out)

	reader := bufio.NewReader(in)

	fmt.Fprintf(out, "\n%s\n", titleStyle.Render("[PASSO 1/2] LOCAL E NOME DO ARQUIVO SQLITE"))
	fmt.Fprintf(out, "%s\n", dimStyle.Render("Pressione ENTER para aceitar o caminho padrão ou digite um novo caminho:"))
	fmt.Fprintf(out, "Caminho [%s]: ", defaultPath)

	rawPath, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	dbPath := NormalizeDBPath(rawPath, defaultPath)

	fmt.Fprintf(out, "\n%s\n", titleStyle.Render("[PASSO 2/2] MODELO INICIAL DO BANCO DE DADOS"))
	printModeOptions(out)

	var mode string
	for {
		fmt.Fprintf(out, "Modelo (default/blank) [default]: ")
		line, rerr := reader.ReadString('\n')
		if rerr != nil && rerr != io.EOF {
			return nil, rerr
		}
		parsed, ok := ParseMode(line)
		if ok {
			mode = parsed
			break
		}
		fmt.Fprintf(out, "  [!] Opção inválida. Escolha 'default' (1) ou 'blank' (2).\n")
		if rerr == io.EOF {
			mode = ModeDefault
			break
		}
	}

	printWizardSummary(out, dbPath, mode)

	return &Result{
		DBPath: dbPath,
		Mode:   mode,
	}, nil
}

func promptPathWithReadline(defaultPath string) (string, error) {
	fmt.Printf("\n%s\n", titleStyle.Render("[PASSO 1/2] LOCAL E NOME DO ARQUIVO SQLITE"))
	fmt.Printf("%s\n", dimStyle.Render("Edite o caminho pré-preenchido abaixo ou pressione ENTER para confirmar:"))

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          promptStyle.Render("  ARQUIVO > "),
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		// Fallback caso o terminal não suporte readline raw
		return "", err
	}
	defer rl.Close()

	line, err := rl.ReadlineWithDefault(defaultPath)
	if err != nil {
		return "", err
	}
	return NormalizeDBPath(line, defaultPath), nil
}

func promptModeWithReadline() (string, error) {
	fmt.Printf("\n%s\n", titleStyle.Render("[PASSO 2/2] MODELO INICIAL DO BANCO DE DADOS"))
	printModeOptions(os.Stdout)

	rl, err := readline.NewEx(&readline.Config{
		Prompt:          promptStyle.Render("  MODELO  > "),
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	})
	if err != nil {
		return "", err
	}
	defer rl.Close()

	for {
		line, err := rl.ReadlineWithDefault(ModeDefault)
		if err != nil {
			return "", err
		}
		if mode, ok := ParseMode(line); ok {
			return mode, nil
		}
		fmt.Println(dimStyle.Render("  [!] Opção inválida. Digite 'default' (ou 1) / 'blank' (ou 2)."))
	}
}

func printWizardBanner(out io.Writer) {
	banner := []string{
		"╔══════════════════════════════════════════════════════════════════════╗",
		"║  LSQL — LEDGER STRUCTURED QUERY LANGUAGE                [SETUP v0.1] ║",
		"║  SISTEMA DE CONTROLE FINANCEIRO PESSOAL / MOTOR SQLITE               ║",
		"╠══════════════════════════════════════════════════════════════════════╣",
		"║  BEM-VINDO! Nenhuma configuração ativa foi encontrada.               ║",
		"║  Vamos configurar seu arquivo de banco de dados inicial.             ║",
		"╚══════════════════════════════════════════════════════════════════════╝",
	}
	for _, line := range banner {
		fmt.Fprintln(out, titleStyle.Render(line))
	}
}

func printModeOptions(out io.Writer) {
	box := []string{
		"┌──────────────────────────────────────────────────────────────────────┐",
		"│  [1] default  -> Cria o banco pré-configurado com as tabelas         │",
		"│                  financeiras padrão e habilita relatórios (report).  │",
		"│                                                                      │",
		"│  [2] blank    -> Cria um arquivo SQLite limpo para você modelar      │",
		"│                  suas próprias tabelas do zero (sem report padrão).  │",
		"└──────────────────────────────────────────────────────────────────────┘",
	}
	for _, line := range box {
		fmt.Fprintln(out, dimStyle.Render(line))
	}
}

func printWizardSummary(out io.Writer, dbPath, mode string) {
	fmt.Fprintln(out)
	fmt.Fprintln(out, okStyle.Render("┌── CONFIGURAÇÃO SELECIONADA ──────────────────────────────────────────┐"))
	fmt.Fprintf(out, "  Arquivo SQLite : %s\n", dbPath)
	fmt.Fprintf(out, "  Modelo Inicial : %s\n", strings.ToUpper(mode))
	fmt.Fprintln(out, okStyle.Render("└──────────────────────────────────────────────────────────────────────┘"))
}

// NormalizeDBPath aplica o fallback para o caminho padrão, expande "~",
// resolve caso o usuário passe apenas um diretório e garante extensão ".db" se nenhuma for informada.
func NormalizeDBPath(input, defaultPath string) string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		trimmed = defaultPath
	}

	expanded := config.ExpandPath(trimmed)

	// Se o usuário digitou um diretório existente (ou terminou com '/'), anexa lsql.db
	if strings.HasSuffix(trimmed, "/") || strings.HasSuffix(trimmed, string(os.PathSeparator)) {
		return filepath.Join(expanded, config.DefaultDBName)
	}
	if info, err := os.Stat(expanded); err == nil && info.IsDir() {
		return filepath.Join(expanded, config.DefaultDBName)
	}

	// Se o nome do arquivo não tiver extensão, adiciona .db
	if filepath.Ext(expanded) == "" {
		expanded += ".db"
	}

	return expanded
}

// ParseMode interpreta a escolha do usuário para o modelo inicial ('default' ou 'blank').
func ParseMode(input string) (string, bool) {
	v := strings.ToLower(strings.TrimSpace(input))
	switch v {
	case "", "1", "d", "def", "default", "deafault":
		return ModeDefault, true
	case "2", "b", "blk", "blank":
		return ModeBlank, true
	default:
		return "", false
	}
}
