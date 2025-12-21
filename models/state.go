package models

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

	// UI Dimensions
	Width  int
	Height int

	// Error Handling
	ErrorMessage string

	// LocalCache
	TaskLists []models.TaskList
	Tasks     map[string]models.Task
}
