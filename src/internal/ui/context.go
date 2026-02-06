package ui

import (
	"fmt"
	"strings"
)

func (m Model) Contexts() string {
	paneID := 0
	var contents strings.Builder

	if len(m.ContextContents) == 0 {
		return "No content available"
	}

	Title(m.CurrentPane, paneID, &contents, " Context")

	for i, content := range m.ContextContents {
		fmt.Fprintf(&contents, "%s", ManageConent(m.ContextCursor, i, content))
	}

	return ManageActivePane(m.CurrentPane, paneID, m.ContextWidth, m.ContextHeight, contents)
}
