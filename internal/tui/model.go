package tui

import (
	"github.com/andre-0303/fiap-gs/internal/domain"
	"github.com/andre-0303/fiap-gs/internal/storage"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	screenDashboard screen = iota
	screenChecklist
	screenTasks
	screenValidate
)

type Model struct {
	screen  screen
	state   *domain.State
	version string
	err     error
	width   int
	height  int

	// dashboard
	menuCursor int

	// checklist
	catIndex  int
	itemIndex int

	// tasks — list navigation
	taskIndex      int
	updatingStatus bool
	statusCursor   int

	// tasks — add form (bubbles/textinput)
	addingTask    bool
	formField     int // 0=title 1=assignee 2=dueDate
	titleInput    textinput.Model
	assigneeInput textinput.Model
	dueDateInput  textinput.Model
	formErr       string
}

func NewModel(state *domain.State, version string) Model {
	title := textinput.New()
	title.Placeholder = "Ex: Criar diagrama ER"
	title.CharLimit = 100
	title.Width = 32
	title.Focus()

	assignee := textinput.New()
	assignee.Placeholder = "Ex: João"
	assignee.CharLimit = 50
	assignee.Width = 32

	dueDate := textinput.New()
	dueDate.Placeholder = "YYYY-MM-DD (opcional)"
	dueDate.CharLimit = 10
	dueDate.Width = 32

	return Model{
		screen:        screenDashboard,
		state:         state,
		version:       version,
		titleInput:    title,
		assigneeInput: assignee,
		dueDateInput:  dueDate,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		switch m.screen {
		case screenDashboard:
			return m.updateDashboard(msg)
		case screenChecklist:
			return m.updateChecklist(msg)
		case screenTasks:
			return m.updateTasks(msg)
		case screenValidate:
			return m.updateValidate(msg)
		}
	default:
		// Route tick/blink messages to active textinput for cursor animation.
		if m.screen == screenTasks && m.addingTask {
			var cmd tea.Cmd
			switch m.formField {
			case 0:
				m.titleInput, cmd = m.titleInput.Update(msg)
			case 1:
				m.assigneeInput, cmd = m.assigneeInput.Update(msg)
			case 2:
				m.dueDateInput, cmd = m.dueDateInput.Update(msg)
			}
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.err != nil {
		return "\n  " + errorStyle.Render("✗ "+m.err.Error()) + "\n\n  Pressione q para sair.\n"
	}
	switch m.screen {
	case screenDashboard:
		return m.viewDashboard()
	case screenChecklist:
		return m.viewChecklist()
	case screenTasks:
		return m.viewTasks()
	case screenValidate:
		return m.viewValidate()
	}
	return ""
}

// reloadState refreshes in-memory state from disk after mutations.
func (m *Model) reloadState() {
	state, err := storage.Load()
	if err != nil {
		m.err = err
		return
	}
	m.state = state
}
