package controls

import (
	"strings"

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

	next := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("next: ") + lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Render("<tab>")
	previous := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("previous: ") + lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Render("<shift><tab>")

	title := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("lazynx") + " " + lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Render("0.1.0")

	controls := lipgloss.NewStyle().Foreground(lipgloss.Color('6')).Width(w1).Align(lipgloss.Left).Render(strings.Join([]string{next, previous}, "  "))
	version := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Width(w2).Align(lipgloss.Right).Render(title)

	return lipgloss.JoinHorizontal(
		lipgloss.Left,
		controls,
		version,
	)
}
