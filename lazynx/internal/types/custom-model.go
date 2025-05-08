package types

import (
	tea "github.com/charmbracelet/bubbletea"
)

type CustomModel interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (CustomModel, tea.Cmd)
	View(width int, height int, focused bool) string
}
