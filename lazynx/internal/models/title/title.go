package title

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lazyengs/lazynx/lazynx/internal/types"
	"github.com/lazyengs/lazynx/pkg/nxlsclient/commands"
)

type TitleModel struct {
	title string
}

func Create(commander *commands.Commander) TitleModel {
	workspace, err := commander.SendWorkspaceRequest(context.Background(), &commands.WorkspaceRequestParams{Reset: false})
	if err != nil {
		fmt.Println(err)
	}

	return TitleModel{
		title: strings.Split(workspace.WorkspacePath, "/")[len(strings.Split(workspace.WorkspacePath, "/"))-1],
	}
}

func (m TitleModel) Init() tea.Cmd {
	return nil
}

func (m TitleModel) Update(msg tea.Msg) (types.CustomModel, tea.Cmd) {
	return m, nil
}

func (m TitleModel) View(width int, height int, focused bool) string {
	return m.title
}
