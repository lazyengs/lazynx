package program

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/lazyengs/lazynx/internal/models/b"
	"github.com/lazyengs/lazynx/internal/models/c"
	"github.com/lazyengs/lazynx/internal/models/projects"
	"github.com/lazyengs/lazynx/internal/styles"
	"github.com/lazyengs/lazynx/internal/types"
	"github.com/lazyengs/lazynx/internal/utils"
	"github.com/lazyengs/pkg/nxlsclient/commands"
)

type (
	ModelId  int
	ModelMap map[ModelId]types.CustomModel
)

type ProgramModel struct {
	models         ModelMap
	viewport       tea.WindowSizeMsg
	focusedModelId ModelId
	commander      *commands.Commander
}

const (
	ProjectsView ModelId = iota
	ViewB
	ViewC
)

func Create(commander *commands.Commander) *tea.Program {
	// Model ID keeps track of the current model the user is
	// focused in as well as the key to get the actual model
	// model from the map.
	currentModelId := ProjectsView

	models := make(ModelMap)
	models[ProjectsView] = projects.Create(commander)
	models[ViewB] = b.Spawn()
	models[ViewC] = c.Spawn()

	model := ProgramModel{
		focusedModelId: currentModelId,
		models:         models,
		commander:      commander,
	}

	return tea.NewProgram(model, tea.WithAltScreen())
}

func (m ProgramModel) Init() tea.Cmd {
	return nil
}

func (m ProgramModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// In order to make the program responsive, we'll need to keep track of
		// the available viewport, as every model's layout will be derived from
		// these dimensions.
		m.viewport = msg
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab":
			m.focusedModelId = ModelId(int(m.focusedModelId + 1))
			if int(m.focusedModelId) > len(m.models)-1 {
				m.focusedModelId = 0
			}
			return m, nil
		case "shift+tab":
			m.focusedModelId = ModelId(int(m.focusedModelId - 1))
			if int(m.focusedModelId) < 0 {
				m.focusedModelId = ModelId(len(m.models) - 1)
			}
			return m, nil
		}
	}

	// If none of the above cases are met, we'll deletate the message
	// to the currently focused model and let it handle it separately
	// and perform any updates necessary.
	currentModel := m.models[m.focusedModelId]
	updatedModel, cmd := currentModel.Update(msg)

	// The resulting model reflects the updated state, and it must be
	// revalidated within our set of models, which is essentialy done
	// by hot-swapping the model with the updated one.
	m.models[m.focusedModelId] = updatedModel

	return m, cmd
}

func (m ProgramModel) View() string {
	// These are all model-related styles. The model decides *what* to render,
	// but the program decides *how* to render it.
	//
	// This involves:
	// - Dimensions
	// - Positioning
	// - Focused states
	//
	// Here, we're allocating the entire viewport width for placing all panes
	// but reserving a single row at the bottom, for general info & controls.
	availableWidth := m.viewport.Width
	availableHeight := m.viewport.Height - 1

	// Since we're on a TUI splitting a dimension in half isn't guaranteed to
	// result in two equal halves -or thirds-, so we'll use a helper function
	// to ensure each pane gets the right dimensions based on their position.
	//
	// This very manual approach to layouts may be revisited in the future in
	// favor of a more flexible and automated layout system.
	//
	// See: https://github.com/charmbracelet/lipgloss/issues/166
	w1, w2 := utils.SafeHalves(availableWidth)
	h1, h2 := utils.SafeHalves(availableHeight)

	h3 := availableHeight

	containers := map[ModelId]lipgloss.Style{
		ProjectsView: styles.InactiveBox,
		ViewB:        styles.InactiveBox,
		ViewC:        styles.InactiveBox,
	}

	containers[m.focusedModelId] = styles.ActiveBox

	projects := containers[ProjectsView].Width(w1 - 2).Height(h1 - 2).Render(m.models[ProjectsView].View(w1-2, h1-2))
	b := containers[ViewB].Width(w1 - 2).Height(h2 - 2).Render(m.models[ViewB].View(w1-2, h2-2))
	c := containers[ViewC].Width(w2 - 2).Height(h3 - 2).Render(m.models[ViewC].View(w2-2, h3-2))

	leftPane := lipgloss.JoinVertical(
		lipgloss.Top,
		projects,
		b,
	)
	rightPane := lipgloss.JoinVertical(
		lipgloss.Top,
		c,
	)

	controls := lipgloss.NewStyle().Width(w1).Foreground(lipgloss.Color('7')).Align(lipgloss.Left).Render("Next view: ⇥ | Previous view: ⇧⇥")
	version := lipgloss.NewStyle().Width(w2).Foreground(lipgloss.Color('7')).Align(lipgloss.Right).Render("Lazynx v0.1.0")

	bottomText := lipgloss.JoinHorizontal(
		lipgloss.Right,
		controls,
		version,
	)

	return lipgloss.JoinVertical(
		lipgloss.Top,
		lipgloss.JoinHorizontal(
			lipgloss.Right,
			leftPane,
			rightPane,
		),
		bottomText,
	)
}
