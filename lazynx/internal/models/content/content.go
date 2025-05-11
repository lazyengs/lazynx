package content

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lazyengs/lazynx/lazynx/internal/types"
)

type ContentModel struct {
}

func Spawn() ContentModel {
	return ContentModel{}
}

func (m ContentModel) Init() tea.Cmd {
	return nil
}

func (m ContentModel) Update(msg tea.Msg) (types.CustomModel, tea.Cmd) {
	return m, nil
}

func (m ContentModel) View(width int, height int, focused bool) string {
	text := []string{
		" _                            ",
		"| |                           ",
		"| | __ _ _____   _ _ __ __  __",
		"| |/ _` |_  / | | | '_ \\\\ \\/ /",
		"| | (_| |/ /| |_| | | | |>  < ",
		"|_|\\__,_/___|\\__, |_| |_/_/\\_\\",
		"              __/ |           ",
		"             |___/           ",
	}

	return lipgloss.JoinVertical(
		lipgloss.Top,
		text...,
	)
}
