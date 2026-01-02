package ui

import (
	"strings"

	"github.com/achintya-7/gtasks+/pkg/tasks"
	"github.com/achintya-7/gtasks+/pkg/tasks/models"
	"github.com/achintya-7/gtasks+/ui/components"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func InitModel() State {
	return State{
		CurrentView:       LoginView,
		PreviousView:      LoginView,
		IsAuthenticated:   false,
		TaskService:       tasks.NewTasksService(),
		CurrentTaskListID: "",
		CurrentTaskID:     "",
		Width:             0,
		Height:            0,
		Tasks:             make(map[string]models.Task),
	}
}

func (s State) Init() tea.Cmd {
	return nil
}

func (s State) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.Width = msg.Width
		s.Height = msg.Height
		return s, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return s, tea.Quit

		case "esc":
			if s.CurrentView != LoginView {
				s.CurrentView = s.PreviousView
				s.PreviousView = LoginView
			}

			return s, nil
		}

		// Route to view-specific handlers
		switch s.CurrentView {
		case LoginView:
			return s.updateLoginView(msg)
		case MenuView:
			return s.updateMenuView(msg)
		case TaskListsView:
			return s.updateTaskListsView(msg)
		default:
			return s, nil
		}
	}

	return s, nil
}

func (s State) View() string {
	if s.Width == 0 {
		return "Loading..."
	}

	var view string
	switch s.CurrentView {
	case LoginView:
		view = s.viewLogin()
	case MenuView:
		view = s.viewMenu()
	case TaskListsView:
		view = s.viewTaskLists()
	default:
		view = "Unknown view"
	}

	// btop-like: full screen with clean border
	content := components.WindowStyle.
		Width(s.Width - 2).
		Height(s.Height - 2).
		Render(view)

	// Center vertically and horizontally
	return lipgloss.Place(
		s.Width,
		s.Height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

// Login View
func (s State) updateLoginView(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter", "l":
			// TODO: Trigger login flow
			s.IsAuthenticated = true
			s.PreviousView = LoginView
			s.CurrentView = MenuView
			return s, nil
		}
	}
	return s, nil
}

func (s State) viewLogin() string {
	var b strings.Builder

	// Title - btop style, clean and minimal
	title := components.Header("GTASKS+")
	b.WriteString(title)
	b.WriteString("\n\n")

	// Welcome message - centered
	welcome := components.NormalTextStyle.
		Align(lipgloss.Center).
		Width(s.Width - 10).
		Render("Welcome to GTasks+")
	b.WriteString(welcome)
	b.WriteString("\n\n")

	// Description - subtle
	desc := components.DimTextStyle.
		Align(lipgloss.Center).
		Width(s.Width - 10).
		Render("Manage your Google Tasks from the terminal")
	b.WriteString(desc)
	b.WriteString("\n\n\n")

	// Login button - centered
	loginBtn := components.ButtonStyle.
		Align(lipgloss.Center).
		Width(s.Width - 10).
		Render("  [L] Login  ")
	b.WriteString(loginBtn)
	b.WriteString("\n\n")

	// Instructions - subtle footer style
	instructions := components.DimTextStyle.
		Align(lipgloss.Center).
		Width(s.Width - 10).
		Render("Press 'L' or Enter to login | 'Q' to quit")
	b.WriteString(instructions)

	return b.String()
}

// Menu View
func (s State) updateMenuView(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "1", "enter":
			// Navigate to Task Lists
			s.PreviousView = MenuView
			s.CurrentView = TaskListsView
			return s, nil
		case "2":
			// TODO: Navigate to Settings
			return s, nil
		case "3", "l":
			// Logout
			s.IsAuthenticated = false
			s.PreviousView = MenuView
			s.CurrentView = LoginView
			return s, nil
		}
	}
	return s, nil
}

func (s State) viewMenu() string {
	var b strings.Builder

	// Title - clean header
	title := components.Header("MAIN MENU")
	b.WriteString(title)
	b.WriteString("\n\n")

	// Menu options - clean list
	options := []string{
		"[1] View Task Lists",
		"[2] Settings",
		"[3] Logout",
	}

	for i, opt := range options {
		option := components.ListItemStyle.
			Width(s.Width - 10).
			Render(opt)
		b.WriteString(option)
		if i < len(options)-1 {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n\n")

	// Footer - subtle
	footer := components.Footer("Press number or Enter to select | 'Q' to quit")
	b.WriteString(footer)

	return b.String()
}
