package ui

import (
	"github.com/achintya-7/gtasks+/pkg/tasks"
	"github.com/achintya-7/gtasks+/pkg/tasks/models"
)

type ViewType int

const (
	LoginView ViewType = iota
	MenuView
	TaskListsView
	TaskView
)

type State struct {
	// View Management
	CurrentView  ViewType
	PreviousView ViewType

	// Auth and API
	IsAuthenticated bool
	TaskService     tasks.TasksService

	// Current TaskList
	CurrentTaskListID string
	CurrentTaskID     string
	DefaultTaskListID string // Track the default task list

	// UI Dimensions
	Width  int
	Height int

	// Error Handling
	ErrorMessage string

	// LocalCache
	TaskLists []models.TaskList
	Tasks     map[string]models.Task

	// Task Lists view state
	taskListList interface{} // Will hold the list.Model, but we'll use type assertion
}
