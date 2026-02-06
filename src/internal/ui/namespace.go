package ui

import (
	"fmt"
	"strings"
)

func (m Model) Namespaces() string {
	paneID := 1
	var contents strings.Builder

	Title(m.CurrentPane, paneID, &contents, " Namespaces")

	if len(m.NamespaceContents) == 0 {
		fmt.Fprintf(&contents, "No content available")
	} else {
		for i, content := range m.NamespaceContents {
			fmt.Fprintf(&contents, "%s", ManageConent(m.NamespaceCursor, i, content))
		}
	}

	return ManageActivePane(m.CurrentPane, paneID, m.NamespaceWidth, m.NamespaceHeight, contents)
}
