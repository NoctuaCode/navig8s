package cmd

import (
	"fmt"
	"os"

	"github.com/NoctuaCode/navig8s/src/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

func Run() {
	p := tea.NewProgram(ui.InitialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("An error occurred: %v", err)
		os.Exit(1)
	}
}
