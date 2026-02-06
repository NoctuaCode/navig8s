package config

import "github.com/charmbracelet/lipgloss"

var (
	BorderStyle            = lipgloss.NewStyle().Border(lipgloss.RoundedBorder())
	ActiveBorderStyle      = BorderStyle.BorderForeground(lipgloss.Color("#f5c2e7"))
	InactiveBorderStyle    = BorderStyle.BorderForeground(lipgloss.Color("#89b4fa"))
	FontStyle              = lipgloss.NewStyle().Foreground(lipgloss.Color("#cdd6f4"))
	ActiveFontStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("#a6e3a1")).Bold(false)
	InactiveFontStyle      = FontStyle.Foreground(lipgloss.Color("#cdd6f4")).Bold(false)
	DeactivatedFontStyle   = FontStyle.Foreground(lipgloss.Color("#6c7086")).Bold(false)
	ActiveTitleFontStyle   = FontStyle.Foreground(lipgloss.Color("#fab387")).Bold(true)
	InactiveTitleFontStyle = FontStyle.Foreground(lipgloss.Color("#6c7086")).Bold(true)
)
