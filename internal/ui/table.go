package ui

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// RenderTable imprime uma tabela Box-Drawing clássica (┌─┬─┐) no writer informado.
// Colunas que contêm apenas valores numéricos são alinhadas à direita automaticamente.
func RenderTable(out io.Writer, theme Theme, columns []string, rows [][]string) {
	if len(columns) == 0 {
		return
	}

	widths := make([]int, len(columns))
	isNumericCol := make([]bool, len(columns))

	for i, col := range columns {
		widths[i] = utf8.RuneCountInString(col)
		isNumericCol[i] = len(rows) > 0
	}

	for _, row := range rows {
		for i := 0; i < len(columns) && i < len(row); i++ {
			cell := sanitizeCell(row[i])
			w := utf8.RuneCountInString(cell)
			if w > widths[i] {
				widths[i] = w
			}
			if isNumericCol[i] && !isNumericValue(cell) {
				isNumericCol[i] = false
			}
		}
	}

	topBorder := buildHorizontalBorder(widths, "┌", "┬", "┐", "─")
	midBorder := buildHorizontalBorder(widths, "├", "┼", "┤", "─")
	botBorder := buildHorizontalBorder(widths, "└", "┴", "┘", "─")

	fmt.Fprintln(out, theme.Border.Render(topBorder))

	// Cabeçalho
	var headerBuilder strings.Builder
	sep := theme.Border.Render("│")
	headerBuilder.WriteString(sep)
	for i, col := range columns {
		padded := padString(col, widths[i], false)
		headerBuilder.WriteString(" ")
		headerBuilder.WriteString(theme.Header.Render(padded))
		headerBuilder.WriteString(" ")
		headerBuilder.WriteString(sep)
	}
	fmt.Fprintln(out, headerBuilder.String())
	fmt.Fprintln(out, theme.Border.Render(midBorder))

	// Linhas de dados
	for _, row := range rows {
		var rowBuilder strings.Builder
		rowBuilder.WriteString(sep)
		for i := range columns {
			val := ""
			if i < len(row) {
				val = sanitizeCell(row[i])
			}
			padded := padString(val, widths[i], isNumericCol[i])
			rowBuilder.WriteString(" ")
			if val == "NULL" {
				rowBuilder.WriteString(theme.Dim.Render(padded))
			} else {
				rowBuilder.WriteString(theme.Cell.Render(padded))
			}
			rowBuilder.WriteString(" ")
			rowBuilder.WriteString(sep)
		}
		fmt.Fprintln(out, rowBuilder.String())
	}

	fmt.Fprintln(out, theme.Border.Render(botBorder))
}

func buildHorizontalBorder(widths []int, left, mid, right, fill string) string {
	var sb strings.Builder
	sb.WriteString(left)
	for i, w := range widths {
		sb.WriteString(strings.Repeat(fill, w+2))
		if i < len(widths)-1 {
			sb.WriteString(mid)
		}
	}
	sb.WriteString(right)
	return sb.String()
}

func padString(s string, width int, alignRight bool) string {
	runeLen := utf8.RuneCountInString(s)
	if runeLen >= width {
		return s
	}
	pad := strings.Repeat(" ", width-runeLen)
	if alignRight {
		return pad + s
	}
	return s + pad
}

func sanitizeCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return s
}

func isNumericValue(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || trimmed == "NULL" {
		return true
	}
	// Permite prefixo monetário simples ou sinal
	cleaned := strings.TrimPrefix(trimmed, "R$")
	cleaned = strings.TrimSpace(cleaned)
	_, err := strconv.ParseFloat(cleaned, 64)
	return err == nil
}
