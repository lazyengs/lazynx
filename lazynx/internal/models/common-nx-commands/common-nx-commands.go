package common_nx_commands

import (
	"context"
	"fmt"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lazyengs/lazynx/lazynx/internal/components"
	"github.com/lazyengs/lazynx/lazynx/internal/icons"
	"github.com/lazyengs/lazynx/lazynx/internal/types"
	"github.com/lazyengs/lazynx/pkg/nxlsclient/commands"
)

type CommandType int

const (
	Generator CommandType = iota
	Executor
	Task
	Nx
)

var iconByCommandType = map[CommandType]string{
	Generator: icons.Browser,
	Executor:  icons.Terminal,
	Task:      icons.Play,
	Nx:        icons.Waves,
}

type Command struct {
	name        string
	commandType CommandType
}

type CommonNxCommands struct {
	cursor   int
	commands []Command
}

func Spawn(commander *commands.Commander) CommonNxCommands {
	commonCommands := []Command{}

	generators := []Command{
		{name: "Generate (UI)", commandType: Generator},
	}

	executors := []Command{
		{name: "run", commandType: Executor},
		{name: "run-many", commandType: Executor},
		{name: "affected", commandType: Executor},
		{name: "affected --graph", commandType: Executor},
		{name: "list", commandType: Executor},
		{name: "migrate", commandType: Executor},
	}

	workspace, err := commander.SendWorkspaceRequest(context.Background(), &commands.WorkspaceRequestParams{Reset: false})
	if err != nil {
		fmt.Println(err)
	}

	paths := []string{}
	for _, value := range workspace.ProjectGraph.Nodes {
		paths = append(paths, filepath.Join(workspace.WorkspacePath, *value.Data.SourceRoot))
	}

	projects, err := commander.SendProjectsByPathsRequest(context.Background(), commands.ProjectsByPathsParams{Paths: paths})
	if err != nil {
		fmt.Println(err)
	}

	targets := make(map[string]string)

	for _, project := range projects {
		for target := range project.Targets {
			targets[target] = target
		}
	}

	tasks := []Command{}

	for target := range targets {
		tasks = append(tasks, Command{name: target, commandType: Task})
	}

	nx := []Command{
		{name: "Add Dependency", commandType: Nx},
		{name: "Add Dev Dependency", commandType: Nx},
	}

	commonCommands = append(commonCommands, generators...)
	commonCommands = append(commonCommands, executors...)
	commonCommands = append(commonCommands, tasks...)
	commonCommands = append(commonCommands, nx...)

	return CommonNxCommands{
		cursor:   0,
		commands: commonCommands,
	}
}

func (m CommonNxCommands) Init() tea.Cmd {
	return nil
}

func (m CommonNxCommands) Update(msg tea.Msg) (types.CustomModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "j":
			m.handleCursorUp()
		case "down", "k":
			m.handleCursorDown()
		}
	}

	return m, nil
}

func (m *CommonNxCommands) handleCursorUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *CommonNxCommands) handleCursorDown() {
	if m.cursor < len(m.commands)-1 {
		m.cursor++
	}
}

func (m CommonNxCommands) View(width int, height int, focused bool) string {
	list := []string{}

	for index, command := range m.commands {
		item := components.Line(components.Text(command.name, components.TextOptions{
			StartAdornment: iconByCommandType[command.commandType],
		}), components.LineOptions{
			Active: focused && m.cursor == index,
			Width:  width,
		})

		list = append(list, item)
	}

	if len(list) > height {
		list = list[0:height]
	}

	return lipgloss.JoinVertical(lipgloss.Top, list...)
}
