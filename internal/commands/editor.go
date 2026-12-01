package commands

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/v0rtx/lsql/internal/ui"
)

// LinePromptFunc define uma função de leitura de linha (seja via readline ou scanner).
type LinePromptFunc func(prompt string, defaultVal string) (string, error)

// CaptureMultilineQuery lê uma query multi-linha linha a linha até encontrar ';' fora de aspas
// (ou o comando '.save'), permitindo cancelar com '.cancel'.
func CaptureMultilineQuery(out io.Writer, theme ui.Theme, readLine LinePromptFunc) (string, error) {
	fmt.Fprintln(out, theme.Dim.Render("  Digite a query SQL (multi-linha). Finalize com ';' (ou '.save') | '.cancel' para abortar:"))

	var lines []string
	for {
		lineNum := len(lines) + 1
		prompt := theme.Prompt.Render(fmt.Sprintf("  %2d> ", lineNum))
		line, err := readLine(prompt, "")
		if err != nil {
			return "", err
		}

		trimmed := strings.TrimSpace(line)
		if trimmed == ".cancel" || trimmed == `\c` {
			return "", errors.New("operação cancelada pelo usuário")
		}
		if trimmed == ".save" {
			break
		}

		lines = append(lines, line)
		joined := strings.Join(lines, "\n")
		if isQueryComplete(joined) {
			break
		}
	}

	result := strings.TrimSpace(strings.Join(lines, "\n"))
	if result == "" {
		return "", errors.New("a query SQL não pode ser vazia")
	}
	return result, nil
}

// OpenExternalEditor abre o editor do sistema ($VISUAL, $EDITOR, nano ou vi) com a query atual
// pré-carregada em um arquivo temporário .sql e retorna o conteúdo salvo após fechar o editor.
func OpenExternalEditor(initialQuery string) (string, error) {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		if _, err := exec.LookPath("nano"); err == nil {
			editor = "nano"
		} else if _, err := exec.LookPath("vim"); err == nil {
			editor = "vim"
		} else {
			editor = "vi"
		}
	}

	tmpFile, err := os.CreateTemp("", "lsql_cmd_*.sql")
	if err != nil {
		return "", fmt.Errorf("falha ao criar arquivo temporário: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	headerComment := "-- LSQL Custom Command Editor\n-- Edite a query SQL abaixo, salve e feche o editor.\n-- Use '?' por ordem de aparição ou '$1', '$2' para parâmetros.\n\n"
	if _, err := tmpFile.WriteString(headerComment + initialQuery + "\n"); err != nil {
		tmpFile.Close()
		return "", err
	}
	tmpFile.Close()

	parts := strings.Fields(editor)
	cmdArgs := append(parts[1:], tmpPath)
	cmd := exec.Command(parts[0], cmdArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("falha ao executar editor externo (%s): %w", editor, err)
	}

	rawBytes, err := os.ReadFile(tmpPath)
	if err != nil {
		return "", err
	}

	// Remove apenas as linhas do cabeçalho automático "-- LSQL Custom Command Editor..."
	var cleanedLines []string
	scanner := bufio.NewScanner(strings.NewReader(string(rawBytes)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "-- LSQL Custom Command Editor") ||
			strings.HasPrefix(line, "-- Edite a query SQL abaixo") ||
			strings.HasPrefix(line, "-- Use '?' por ordem de aparição") {
			continue
		}
		cleanedLines = append(cleanedLines, line)
	}

	finalQuery := strings.TrimSpace(strings.Join(cleanedLines, "\n"))
	if finalQuery == "" {
		return "", errors.New("edição cancelada (query vazia)")
	}
	return finalQuery, nil
}

// PrintCommandPreview imprime a query atual numerada linha por linha em um quadro retrô.
func PrintCommandPreview(out io.Writer, theme ui.Theme, cmd *CustomCommand) {
	fmt.Fprintln(out, theme.Border.Render("┌── COMANDO: "+strings.ToUpper(cmd.Name)+" ───────────────────────────────────────────────"))
	if cmd.Description != "" {
		fmt.Fprintf(out, "%s %s\n", theme.Dim.Render("│ Descrição :"), cmd.Description)
	}
	fmt.Fprintf(out, "%s %d\n", theme.Dim.Render("│ Parâmetros:"), cmd.ParamCount)
	fmt.Fprintln(out, theme.Border.Render("├───────────────────────────────────────────────────────────────────────"))
	lines := strings.Split(cmd.Query, "\n")
	for i, l := range lines {
		num := theme.Dim.Render(fmt.Sprintf("│ %2d │ ", i+1))
		fmt.Fprintf(out, "%s%s\n", num, theme.Primary.Render(l))
	}
	fmt.Fprintln(out, theme.Border.Render("└───────────────────────────────────────────────────────────────────────"))
}

func isQueryComplete(sqlText string) bool {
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
