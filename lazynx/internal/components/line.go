package components

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/lazyengs/lazynx/lazynx/internal/icons"
	"github.com/lazyengs/lazynx/lazynx/internal/utils"
)

type LineOptions struct {
	Active      bool
	Collapsed   bool
	Collapsible bool
	IndentLevel int
	Width       int
}

func Line(text string, options LineOptions) string {
	style := lipgloss.NewStyle()

	if options.Active {
		style = style.Background(lipgloss.Color("6")).Foreground(lipgloss.Color("0")).Bold(true)
	}

	if options.Collapsible {
		if options.Collapsed {
			text = icons.ChevronRight + " " + text
		} else {
			text = icons.ChevronDown + " " + text
		}
	}

	if options.IndentLevel > 0 {
		text = utils.Indent(text, options.IndentLevel)
	}

	if options.Width > 0 {
		style = style.Width(options.Width)
	}

	return style.Render(text)
}
