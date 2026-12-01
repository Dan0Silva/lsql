package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	ThemeAmber   = "amber"
	ThemeGreen   = "green"
	ThemeIBMBlue = "ibm-blue"
	ThemeMono    = "mono"
)

// Theme agrupa os estilos Lipgloss da paleta retrô selecionada.
type Theme struct {
	Name    string
	Primary lipgloss.Style
	Header  lipgloss.Style
	Border  lipgloss.Style
	Cell    lipgloss.Style
	Dim     lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Error   lipgloss.Style
	Prompt  lipgloss.Style
}

// AvailableThemes retorna a lista de temas retrô suportados.
func AvailableThemes() []string {
	return []string{ThemeAmber, ThemeGreen, ThemeIBMBlue, ThemeMono}
}

// GetTheme retorna a configuração de cores para o tema solicitado (padrão: amber).
func GetTheme(name string) Theme {
	clean := strings.ToLower(strings.TrimSpace(name))

	var (
		primaryColor lipgloss.Color
		borderColor  lipgloss.Color
		dimColor     lipgloss.Color
	)

	switch clean {
	case ThemeGreen, "phosphor":
		clean = ThemeGreen
		primaryColor = lipgloss.Color("#33FF33")
		borderColor = lipgloss.Color("#1E9E1E")
		dimColor = lipgloss.Color("#247A24")
	case ThemeIBMBlue, "blue", "ibm", "borland":
		clean = ThemeIBMBlue
		primaryColor = lipgloss.Color("#55FFFF")
		borderColor = lipgloss.Color("#3399FF")
		dimColor = lipgloss.Color("#3B78A8")
	case ThemeMono, "classic-mono", "bw":
		clean = ThemeMono
		primaryColor = lipgloss.Color("#FFFFFF")
		borderColor = lipgloss.Color("#B0B0B0")
		dimColor = lipgloss.Color("#808080")
	default:
		clean = ThemeAmber
		primaryColor = lipgloss.Color("#FFB000")
		borderColor = lipgloss.Color("#C88A00")
		dimColor = lipgloss.Color("#906820")
	}

	return Theme{
		Name:    clean,
		Primary: lipgloss.NewStyle().Foreground(primaryColor),
		Header:  lipgloss.NewStyle().Foreground(primaryColor).Bold(true),
		Border:  lipgloss.NewStyle().Foreground(borderColor),
		Cell:    lipgloss.NewStyle().Foreground(lipgloss.Color("#EAEAEA")),
		Dim:     lipgloss.NewStyle().Foreground(dimColor),
		Success: lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B")).Bold(true),
		Warning: lipgloss.NewStyle().Foreground(lipgloss.Color("#F1FA8C")).Bold(true),
		Error:   lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5555")).Bold(true),
		Prompt:  lipgloss.NewStyle().Foreground(primaryColor).Bold(true),
	}
}
