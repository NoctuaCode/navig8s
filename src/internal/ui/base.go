package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/NoctuaCode/navig8s/src/config"
	"github.com/NoctuaCode/navig8s/src/internal/service"
	"github.com/NoctuaCode/navig8s/src/internal/utils"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	CurrentPane       int
	ContextWidth      int
	ContextHeight     int
	ContextCursor     int
	NamespaceWidth    int
	NamespaceHeight   int
	NamespaceCursor   int
	ResourceWidth     int
	ResourceHeight    int
	ResourceCursor    int
	PreviewWidth      int
	PreviewHeight     int
	PreviewCursor     int
	ContextContents   []string
	NamespaceContents []string
	ResourceContents  []string
	PreviewContents   []string
}

func InitialModel() Model {
	var currentKubeContext int
	kubeContexts, err := service.ListContextNames()
	if err != nil {
		fmt.Printf("Enable to retrieve context names: %v", err)
		os.Exit(1)
	}
	contextContents := make([]string, len(kubeContexts))

	for i, kubeContext := range kubeContexts {
		contextContents = append(contextContents, kubeContext.Name)
		if kubeContext.IsCurrent {
			currentKubeContext = i
		}
	}

	contextNamespaces, err := service.ListNamespaces()
	if err != nil {
		fmt.Printf("Enable to retrieve namespace names: %v", err)
		os.Exit(1)
	}

	return Model{
		ContextContents:   contextContents,
		ContextCursor:     currentKubeContext,
		NamespaceContents: contextNamespaces,
		ResourceContents:  []string{},
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	// Key bindings
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "j":
			switch m.CurrentPane {
			case 0:
				if m.ContextCursor < len(m.ContextContents)-1 {
					m.ContextCursor++
				} else {
					m.ContextCursor = 0
				}
			case 1:
				if m.NamespaceCursor < len(m.NamespaceContents)-1 {
					m.NamespaceCursor++
				} else {
					m.NamespaceCursor = 0
				}
			}
		case "k":
			switch m.CurrentPane {
			case 0:
				if m.ContextCursor > 0 {
					m.ContextCursor--
				} else {
					m.ContextCursor = len(m.ContextContents) - 1
				}
			case 1:
				if m.NamespaceCursor > 0 {
					m.NamespaceCursor--
				} else {
					m.NamespaceCursor = len(m.NamespaceContents) - 1
				}
			}
		case "h":
			if m.CurrentPane > 0 {
				m.CurrentPane--
			}
		case "l":
			if m.CurrentPane < 3 {
				m.CurrentPane++
			}
		}
	// Window size
	case tea.WindowSizeMsg:
		width := msg.Width - 6
		m.ContextWidth = utils.Percentage(width, 10)
		m.ContextHeight = msg.Height - 2
		m.NamespaceWidth = utils.Percentage(width, 20)
		m.NamespaceHeight = msg.Height - 2
		m.ResourceWidth = utils.Percentage(width, 30)
		m.ResourceHeight = msg.Height - 2
		m.PreviewWidth = utils.Percentage(width, 40)
		m.PreviewHeight = msg.Height - 2
	}
	return m, nil
}

func (m Model) View() string {
	if m.ContextWidth == 0 || m.ContextHeight == 0 {
		return "Loading..."
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, m.Contexts(), m.Namespaces(), m.Resources(), m.Preview())
}

func Title(currentPane int, paneId int, contents *strings.Builder, title string) {
	if currentPane == paneId {
		fmt.Fprintf(contents, "%s\n", config.ActiveTitleFontStyle.Render(title))
	} else {
		fmt.Fprintf(contents, "%s\n", config.InactiveTitleFontStyle.Render(title))
	}
	fmt.Fprintf(contents, "%s\n", " ")
}

func ManageConent(cursor int, index int, content string) string {
	fontStyle := config.InactiveFontStyle

	cursorStyle := " "
	if cursor == index {
		fontStyle = config.ActiveFontStyle
		cursorStyle = ">"
		content = fmt.Sprintf("%s %s", cursorStyle, content)
	}

	return fmt.Sprintf("%s\n", fontStyle.Inline(false).Render(content))
}

func ManageActivePane(currentPane int, paneId int, width int, height int, contents strings.Builder) string {
	if currentPane == paneId {
		return config.ActiveBorderStyle.Width(width).Height(height).Render(contents.String())
	} else {
		return config.InactiveBorderStyle.Width(width).Height(height).Render(contents.String())
	}
}
