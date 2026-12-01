package ui

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const bannerInnerWidth = 72

// PrintBanner renderiza o cabeçalho retrô estilo mainframe/COBOL no início da sessão REPL.
func PrintBanner(out io.Writer, theme Theme, version, dbPath, mode string) {
	top := "╔" + strings.Repeat("═", bannerInnerWidth) + "╗"
	mid := "╠" + strings.Repeat("═", bannerInnerWidth) + "╣"
	bot := "╚" + strings.Repeat("═", bannerInnerWidth) + "╝"

	refMonth := time.Now().Format("01/2006")
	shortDB := shortenPath(dbPath, 42)

	line1 := formatBannerRow(fmt.Sprintf("LSQL — LEDGER STRUCTURED QUERY LANGUAGE"), fmt.Sprintf("[v%s]", version))
	line2 := formatBannerRow("PERSONAL FINANCIAL TERMINAL // PURE SQLITE ENGINE", fmt.Sprintf("REF: %s", refMonth))
	line3 := formatBannerRow(fmt.Sprintf("DB   : %s", shortDB), fmt.Sprintf("MODE : %s", strings.ToUpper(mode)))
	line4 := formatBannerRow("HINT : Digite 'help' para comandos ou queries SQL finalizadas com ';'", fmt.Sprintf("THEME: %s", strings.ToUpper(theme.Name)))

	fmt.Fprintln(out, theme.Border.Render(top))
	fmt.Fprintln(out, renderBannerLine(theme, line1, true))
	fmt.Fprintln(out, renderBannerLine(theme, line2, false))
	fmt.Fprintln(out, theme.Border.Render(mid))
	fmt.Fprintln(out, renderBannerLine(theme, line3, false))
	fmt.Fprintln(out, renderBannerLine(theme, line4, false))
	fmt.Fprintln(out, theme.Border.Render(bot))
}

func formatBannerRow(left, right string) string {
	leftLen := utf8.RuneCountInString(left)
	rightLen := utf8.RuneCountInString(right)
	avail := bannerInnerWidth - 4 // 2 espaços de margem de cada lado
	spaces := avail - leftLen - rightLen
	if spaces < 1 {
		spaces = 1
	}
	content := "  " + left + strings.Repeat(" ", spaces) + right + "  "
	// Garante largura exata em runes
	runes := []rune(content)
	if len(runes) > bannerInnerWidth {
		return string(runes[:bannerInnerWidth])
	}
	if len(runes) < bannerInnerWidth {
		return content + strings.Repeat(" ", bannerInnerWidth-len(runes))
	}
	return content
}

func renderBannerLine(theme Theme, content string, bold bool) string {
	bar := theme.Border.Render("║")
	if bold {
		return bar + theme.Header.Render(content) + bar
	}
	return bar + theme.Primary.Render(content) + bar
}

func shortenPath(p string, maxLen int) string {
	if utf8.RuneCountInString(p) <= maxLen {
		return p
	}
	base := filepath.Base(p)
	dir := filepath.Base(filepath.Dir(p))
	short := filepath.Join("...", dir, base)
	if utf8.RuneCountInString(short) <= maxLen {
		return short
	}
	runes := []rune(p)
	return "..." + string(runes[len(runes)-(maxLen-3):])
}
