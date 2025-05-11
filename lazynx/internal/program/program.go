package program

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	common_nx_commands "github.com/lazyengs/lazynx/lazynx/internal/models/common-nx-commands"
	"github.com/lazyengs/lazynx/lazynx/internal/models/content"
	"github.com/lazyengs/lazynx/lazynx/internal/models/controls"
	"github.com/lazyengs/lazynx/lazynx/internal/models/projects"
	"github.com/lazyengs/lazynx/lazynx/internal/models/title"
	"github.com/lazyengs/lazynx/lazynx/internal/styles"
	"github.com/lazyengs/lazynx/lazynx/internal/types"
	"github.com/lazyengs/lazynx/lazynx/internal/utils"
	"github.com/lazyengs/lazynx/pkg/nxlsclient"
)

type (
	ModelId  int
	ModelMap map[ModelId]types.CustomModel
)

type ProgramModel struct {
	models         ModelMap
	viewport       *tea.WindowSizeMsg
	focusedModelId ModelId
	client         *nxlsclient.Client
	ctx            context.Context
}

const (
	TitleView ModelId = iota
	ProjectsView
	CommonNxCommandsView
	ContentView
)

func Create(client *nxlsclient.Client, ctx context.Context) *tea.Program {
	// Model ID keeps track of the current model the user is
	// focused in as well as the key to get the actual model
	// model from the map.
	currentModelId := TitleView

	models := make(ModelMap)
	models[TitleView] = title.Create(client.Commander)
	models[ProjectsView] = projects.Create(client.Commander)
	models[CommonNxCommandsView] = common_nx_commands.Spawn(client.Commander)
	models[ContentView] = content.Spawn()

	model := ProgramModel{
		focusedModelId: currentModelId,
		models:         models,
		client:         client,
		ctx:            ctx,
		viewport:       nil,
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
		m.viewport = &msg
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.client.Stop(m.ctx)
			m.ctx.Done()
			return m, tea.Quit
		case "tab", "l":
			m.focusedModelId = ModelId(int(m.focusedModelId + 1))
			if int(m.focusedModelId) > len(m.models)-1 {
				m.focusedModelId = 0
			}
			return m, nil
		case "shift+tab", "h":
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
	// revalidated within our set of models, which is essentially done
	// by hot-swapping the model with the updated one.
	m.models[m.focusedModelId] = updatedModel

	return m, cmd
}

func (m ProgramModel) View() string {
	if m.viewport == nil {
		return ""
	}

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
	w1, w2 := utils.SafeProportions(availableWidth, 1, 2)
	h1, h2 := utils.SafeHalves(availableHeight)

	h3 := availableHeight

	containers := map[ModelId]lipgloss.Style{
		TitleView:            styles.InactiveBox,
		ProjectsView:         styles.InactiveBox,
		CommonNxCommandsView: styles.InactiveBox,
		ContentView:          styles.InactiveBox,
	}

	containers[m.focusedModelId] = styles.ActiveBox

	title := containers[TitleView].
		Width(w1 - 2).
		Height(1).
		Render(m.models[TitleView].
			View(w1-2, 1, m.focusedModelId == TitleView))
	projects := containers[ProjectsView].
		Width(w1 - 2).
		Height(h1 - 3).
		Render(m.models[ProjectsView].
			View(w1-2, h1-3, m.focusedModelId == ProjectsView))
	commonNxCommands := containers[CommonNxCommandsView].
		Width(w1 - 2).
		Height(h2 - 4).
		Render(m.models[CommonNxCommandsView].
			View(w1-2, h2-4, m.focusedModelId == CommonNxCommandsView))
	content := containers[ContentView].
		Width(w2 - 2).
		Height(h3 - 2).
		Render(m.models[ContentView].
			View(w2-2, h3-2, m.focusedModelId == ContentView))

	leftPane := lipgloss.JoinVertical(
		lipgloss.Top,
		title,
		projects,
		commonNxCommands,
	)
	rightPane := lipgloss.JoinVertical(
		lipgloss.Top,
		content,
	)

	bottomText := controls.Spawn().View(availableWidth, 1, false)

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
