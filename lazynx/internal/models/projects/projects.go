package projects

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lazyengs/lazynx/lazynx/internal/components"
	"github.com/lazyengs/lazynx/lazynx/internal/icons"
	"github.com/lazyengs/lazynx/lazynx/internal/types"
	"github.com/lazyengs/lazynx/pkg/nxlsclient/commands"
	nxtypes "github.com/lazyengs/lazynx/pkg/nxlsclient/nx-types"
)

type Target struct {
	name   string
	entity *nxtypes.TargetConfiguration
}

type Project struct {
	name    string
	open    bool
	entity  *nxtypes.ProjectConfiguration
	targets []*Target
}

type ProjectsModel struct {
	cursor   []int
	projects []*Project
}

func Create(commander *commands.Commander) ProjectsModel {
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

	// Create a list out of the projects
	sortedProjects := []*nxtypes.ProjectConfiguration{}
	for _, project := range projects {
		sortedProjects = append(sortedProjects, project)
	}

	// Sort them alpabetically
	sort.Slice(sortedProjects, func(i, j int) bool {
		return *sortedProjects[i].Name < *sortedProjects[j].Name
	})

	projectList := []*Project{}
	for _, project := range sortedProjects {
		targets := []*Target{}
		for targetName, target := range project.Targets {
			targets = append(targets, &Target{name: targetName, entity: &target})
		}

		projectList = append(projectList, &Project{
			name:    *project.Name,
			open:    false,
			entity:  project,
			targets: targets,
		})
	}

	return ProjectsModel{
		cursor:   []int{0},
		projects: projectList,
	}
}

func (m ProjectsModel) Init() tea.Cmd {
	return nil
}

func (m ProjectsModel) Update(msg tea.Msg) (types.CustomModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			m.handleCursorUp()
		case "down", "j":
			m.handleCursorDown()
		case "enter", "space":
			m.handleEnter()
		}
	}

	return m, nil
}

func (m ProjectsModel) View(width int, height int, focused bool) string {
	list := []string{}

	for projectIndex, project := range m.projects {
		item := components.Line(components.Text(project.name, components.TextOptions{
			StartAdornment: icons.Package,
		}), components.LineOptions{
			Active:      focused && len(m.cursor) == 1 && projectIndex == m.cursor[0],
			Collapsible: true,
			Collapsed:   !project.open,
			Width:       width,
		})

		list = append(list, item)

		if project.open {
			for targetIndex, target := range project.targets {
				adornment := icons.TreeIndentGuide

				if targetIndex == len(project.targets)-1 {
					adornment = icons.TreeIndentGuideLast
				}

				item := components.Line(components.Text(target.name, components.TextOptions{
					StartAdornment: adornment,
				}), components.LineOptions{
					Active: focused && len(m.cursor) == 2 && m.cursor[0] == projectIndex && m.cursor[1] == targetIndex,
					Width:  width,
				})

				list = append(list, item)
			}
		}
	}

	return lipgloss.JoinVertical(lipgloss.Top, list...)
}

func (m *ProjectsModel) handleCursorUp() {
	if len(m.cursor) == 0 {
		return
	}

	// If we're in a project's targets
	if len(m.cursor) == 2 {
		if m.cursor[1] > 0 {
			// Move to previous target
			m.cursor[1]--
		} else {
			// Move back to parent project
			m.cursor = m.cursor[:1]
		}
		return
	}

	// We're at project level
	if m.cursor[0] > 0 {
		prevProject := m.projects[m.cursor[0]-1]
		if prevProject.open && len(prevProject.entity.Targets) > 0 {
			// Move to the last target of previous open project
			m.cursor = []int{m.cursor[0] - 1, len(prevProject.entity.Targets) - 1}
		} else {
			// Move to previous project
			m.cursor[0]--
		}
	}
}

func (m *ProjectsModel) handleCursorDown() {
	if len(m.cursor) == 0 {
		return
	}

	// If we're in a project's targets
	if len(m.cursor) == 2 {
		currentProject := m.projects[m.cursor[0]]
		if m.cursor[1] < len(currentProject.entity.Targets)-1 {
			// Move to next target
			m.cursor[1]++
		} else if m.cursor[0] < len(m.projects)-1 {
			// Move to next project
			m.cursor = []int{m.cursor[0] + 1}
		}
		return
	}

	// We're at project level
	currentProject := m.projects[m.cursor[0]]
	if currentProject.open && len(currentProject.entity.Targets) > 0 {
		// Move into first target
		m.cursor = append(m.cursor, 0)
	} else if m.cursor[0] < len(m.projects)-1 {
		// Move to next project
		m.cursor[0]++
	}
}

func (m *ProjectsModel) handleEnter() {
	project := m.projects[m.cursor[0]]

	if len(m.cursor) > 1 && project.open {
		// TODO: Implement target event
		// target := m.projects[m.cursor[1]]

		return
	}

	project.open = !project.open
}
