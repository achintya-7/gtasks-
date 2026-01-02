package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/achintya-7/gtasks+/ui/components"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type taskListDelegate struct{}

func (d taskListDelegate) Height() int                             { return 1 }
func (d taskListDelegate) Spacing() int                            { return 0 }
func (d taskListDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d taskListDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	taskList, ok := item.(taskListItem)
	if !ok {
		return
	}

	// Check if this is the default task list
	isDefault := taskList.isDefault
	defaultIndicator := ""
	if isDefault {
		defaultIndicator = components.InfoStyle.Render(" [DEFAULT]")
	}

	// Check if this item is selected
	isSelected := index == m.Index()
	style := components.ListItemStyle
	if isSelected {
		style = components.ListItemSelectedStyle
	}

	// Render list item
	itemText := fmt.Sprintf("%s%s", taskList.name, defaultIndicator)
	rendered := style.Width(m.Width() - 2).Render(itemText)
	fmt.Fprint(w, rendered)
}

type taskListItem struct {
	id        string
	name      string
	isDefault bool
}

func (i taskListItem) FilterValue() string { return i.name }

func (s State) updateTaskListsView(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Load task lists if needed
	if len(s.TaskLists) == 0 {
		taskLists, err := s.TaskService.GetTaskLists()
		if err != nil {
			s.ErrorMessage = fmt.Sprintf("Error loading task lists: %v", err)
			return s, nil
		}
		s.TaskLists = taskLists
	}

	// Get or initialize default task list ID
	if s.DefaultTaskListID == "" {
		defaultList, _ := s.TaskService.DefaultTaskList()
		s.DefaultTaskListID = defaultList.TaskListID
	}

	// Get list model from state
	var listModel list.Model
	if s.taskListList != nil {
		if lm, ok := s.taskListList.(list.Model); ok {
			listModel = lm
		}
	}

	// Initialize list if needed
	if listModel.Width() == 0 && s.Width > 0 && s.Height > 0 {
		items := s.buildTaskListItems()
		delegate := taskListDelegate{}
		listModel = list.New(items, delegate, s.Width-10, s.Height-12)
		listModel.SetShowStatusBar(false)
		listModel.SetFilteringEnabled(false)
		listModel.Styles.Title = components.TitleStyle
		listModel.Styles.NoItems = components.DimTextStyle
		s.taskListList = listModel
	}

	// Handle special keys
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			// Select task list and set as default
			if selectedItem := listModel.SelectedItem(); selectedItem != nil {
				item := selectedItem.(taskListItem)
				s.CurrentTaskListID = item.id
				s.DefaultTaskListID = item.id // Last selected becomes default

				// Refresh list items to show new default
				items := s.buildTaskListItems()
				selectedIndex := listModel.Index()
				listModel.SetItems(items)
				if selectedIndex < len(items) {
					listModel.Select(selectedIndex)
				}
				s.taskListList = listModel
				return s, nil
			}
		case "esc", "q":
			// Go back to menu
			s.PreviousView = TaskListsView
			s.CurrentView = MenuView
			s.taskListList = nil
			return s, nil
		}
	}

	// Update the list model for navigation
	var cmd tea.Cmd
	listModel, cmd = listModel.Update(msg)
	s.taskListList = listModel

	return s, cmd
}

func (s State) buildTaskListItems() []list.Item {
	items := make([]list.Item, 0, len(s.TaskLists))
	for _, tl := range s.TaskLists {
		item := taskListItem{
			id:        tl.TaskListID,
			name:      tl.TaskListName,
			isDefault: tl.TaskListID == s.DefaultTaskListID,
		}
		items = append(items, item)
	}
	return items
}

func (s State) viewTaskLists() string {
	var b strings.Builder

	// Title
	title := components.Header("TASK LISTS")
	b.WriteString(title)
	b.WriteString("\n\n")

	// Get list model
	var listModel list.Model
	if s.taskListList != nil {
		if lm, ok := s.taskListList.(list.Model); ok {
			listModel = lm
		}
	}

	// If no list, show error or empty state
	if listModel.Width() == 0 {
		if len(s.TaskLists) == 0 {
			return components.ErrorStyle.Render("No task lists available")
		}
		// List will be created in update on next render
		return "Loading..."
	}

	// Render list
	listView := listModel.View()
	b.WriteString(listView)
	b.WriteString("\n\n")

	// Footer with instructions
	instructions := components.Footer("↑↓ Navigate | Enter: Select & Set Default | Esc/Q: Back")
	b.WriteString(instructions)

	return b.String()
}
