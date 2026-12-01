package ui

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderTable(t *testing.T) {
	theme := GetTheme(ThemeMono)
	cols := []string{"ID", "Descricao", "Valor"}
	rows := [][]string{
		{"1", "Salario", "5000.00"},
		{"2", "Aluguel", "-1500.00"},
	}

	var buf bytes.Buffer
	RenderTable(&buf, theme, cols, rows)
	out := buf.String()

	expectedTokens := []string{
		"┌", "┬", "┐",
		"├", "┼", "┤",
		"└", "┴", "┘",
		"Descricao", "Salario", "5000.00", "-1500.00",
	}

	for _, tok := range expectedTokens {
		if !strings.Contains(out, tok) {
			t.Errorf("expected table output to contain %q, got:\n%s", tok, out)
		}
	}
}

func TestGetTheme(t *testing.T) {
	if got := GetTheme("green").Name; got != ThemeGreen {
		t.Errorf("expected theme %q, got %q", ThemeGreen, got)
	}
	if got := GetTheme("ibm-blue").Name; got != ThemeIBMBlue {
		t.Errorf("expected theme %q, got %q", ThemeIBMBlue, got)
	}
	if got := GetTheme("unknown").Name; got != ThemeAmber {
		t.Errorf("expected fallback theme %q, got %q", ThemeAmber, got)
	}
}
