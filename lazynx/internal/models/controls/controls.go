package controls

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lazyengs/lazynx/lazynx/internal/types"
	"github.com/lazyengs/lazynx/lazynx/internal/utils"
)

type ControlsModel struct {
}

func Spawn() ControlsModel {
	return ControlsModel{}
}

func (m ControlsModel) Init() tea.Cmd {
	return nil
}

func (m ControlsModel) Update(msg tea.Msg) (types.CustomModel, tea.Cmd) {
	return m, nil
}

func (m ControlsModel) View(width int, height int, focused bool) string {
	w1, w2 := utils.SafeHalves(width)

	controls := lipgloss.NewStyle().Foreground(lipgloss.Color('4')).Width(w1).Align(lipgloss.Left).Render("Next view: ⇥ | Previous view: ⇧⇥")
	version := lipgloss.NewStyle().Width(w2).Align(lipgloss.Right).Render("Lazynx v0.1.0")

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		controls,
		version,
	)
}
