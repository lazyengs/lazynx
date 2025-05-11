package styles

import (
	"github.com/charmbracelet/lipgloss"
)

var Box = lipgloss.NewStyle().Border(lipgloss.NormalBorder())

var (
	ActiveBox   = Box.BorderForeground(lipgloss.Color("6"))
	InactiveBox = Box.BorderForeground(lipgloss.Color("15"))
)
