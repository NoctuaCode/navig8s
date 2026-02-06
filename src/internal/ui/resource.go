package ui

import (
	"fmt"
	"strings"
)

func (m Model) Resources() string {
	paneID := 2
	var contents strings.Builder

	Title(m.CurrentPane, paneID, &contents, " Resources")

	if len(m.ResourceContents) == 0 {
		fmt.Fprintf(&contents, "No content available")
	} else {
		for i, content := range m.ResourceContents {
			fmt.Fprintf(&contents, "%s", ManageConent(m.ResourceCursor, i, content))
		}
	}

	return ManageActivePane(m.CurrentPane, paneID, m.ResourceWidth, m.ResourceHeight, contents)
}
