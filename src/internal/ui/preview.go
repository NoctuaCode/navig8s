package ui

import (
	"fmt"
	"strings"
)

func (m Model) Preview() string {
	paneID := 3
	var contents strings.Builder

	Title(m.CurrentPane, paneID, &contents, " Preview")

	if len(m.PreviewContents) == 0 {
		fmt.Fprintf(&contents, "No content available")
	} else {
		for i, content := range m.PreviewContents {
			fmt.Fprintf(&contents, "%s", ManageConent(m.PreviewCursor, i, content))
		}
	}

	return ManageActivePane(m.CurrentPane, paneID, m.PreviewWidth, m.PreviewHeight, contents)
}
