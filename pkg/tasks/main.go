package tasks

import (
	"errors"
	"fmt"
	"time"

	"github.com/achintya-7/gtasks+/pkg/tasks/models"
)

type TasksService interface {
	GetTaskLists() ([]models.TaskList, error)
	CreateTaskList(taskList models.TaskList) (models.TaskList, error)
	UpdateTaskList(taskList models.TaskList) (models.TaskList, error)
	DeleteTaskList(taskListID string) error
	GetTasks(taskListID string) ([]models.Task, error)
	CreateTask(task models.Task) (models.Task, error)
	UpdateTask(task models.Task) (models.Task, error)
	DeleteTask(taskID string) error
	CompleteTask(taskID string) error
	DefaultTaskList() (models.TaskList, error)
}

type TasksServiceImpl struct {
	// In-memory storage for dummy data
	taskLists  map[string]models.TaskList
	tasks      map[string][]models.Task
	nextID     int
	nextListID int
}

func NewTasksService() TasksService {
	service := &TasksServiceImpl{
		taskLists:  make(map[string]models.TaskList),
		tasks:      make(map[string][]models.Task),
		nextID:     8, // Start after dummy tasks
		nextListID: 4, // Start after dummy lists
	}

	// Initialize with dummy data
	service.initDummyData()

	return service
}

func (s *TasksServiceImpl) initDummyData() {
	// Create dummy task lists
	taskList1 := models.TaskList{
		TaskListID:   "list-1",
		TaskListName: "Personal Tasks",
	}
	taskList2 := models.TaskList{
		TaskListID:   "list-2",
		TaskListName: "Work Projects",
	}
	taskList3 := models.TaskList{
		TaskListID:   "list-3",
		TaskListName: "Shopping List",
	}

	s.taskLists[taskList1.TaskListID] = taskList1
	s.taskLists[taskList2.TaskListID] = taskList2
	s.taskLists[taskList3.TaskListID] = taskList3

	// Create dummy tasks for list-1
	now := time.Now()
	s.tasks[taskList1.TaskListID] = []models.Task{
		{
			TaskListID:      taskList1.TaskListID,
			TaskID:          "task-1",
			TaskName:        "Complete TUI implementation",
			TaskDescription: "Finish building the task management UI with Bubbletea",
			TaskDueDate:     now.Add(24 * time.Hour).Format("2006-01-02"),
			TaskCompleted:   false,
			TaskCreatedAt:   now.Add(-48 * time.Hour),
			TaskUpdatedAt:   now.Add(-24 * time.Hour),
		},
		{
			TaskListID:      taskList1.TaskListID,
			TaskID:          "task-2",
			TaskName:        "Review code changes",
			TaskDescription: "Go through the pull requests and review changes",
			TaskDueDate:     now.Add(12 * time.Hour).Format("2006-01-02"),
			TaskCompleted:   true,
			TaskCreatedAt:   now.Add(-72 * time.Hour),
			TaskUpdatedAt:   now.Add(-12 * time.Hour),
		},
		{
			TaskListID:      taskList1.TaskListID,
			TaskID:          "task-3",
			TaskName:        "Write documentation",
			TaskDescription: "Document the API and usage examples",
			TaskDueDate:     "",
			TaskCompleted:   false,
			TaskCreatedAt:   now.Add(-96 * time.Hour),
			TaskUpdatedAt:   now.Add(-96 * time.Hour),
		},
	}

	// Create dummy tasks for list-2
	s.tasks[taskList2.TaskListID] = []models.Task{
		{
			TaskListID:      taskList2.TaskListID,
			TaskID:          "task-4",
			TaskName:        "Prepare presentation",
			TaskDescription: "Create slides for the quarterly review",
			TaskDueDate:     now.Add(48 * time.Hour).Format("2006-01-02"),
			TaskCompleted:   false,
			TaskCreatedAt:   now.Add(-24 * time.Hour),
			TaskUpdatedAt:   now.Add(-24 * time.Hour),
		},
		{
			TaskListID:      taskList2.TaskListID,
			TaskID:          "task-5",
			TaskName:        "Team meeting",
			TaskDescription: "Discuss project roadmap and milestones",
			TaskDueDate:     now.Format("2006-01-02"),
			TaskCompleted:   false,
			TaskCreatedAt:   now.Add(-12 * time.Hour),
			TaskUpdatedAt:   now.Add(-12 * time.Hour),
		},
	}

	// Create dummy tasks for list-3
	s.tasks[taskList3.TaskListID] = []models.Task{
		{
			TaskListID:      taskList3.TaskListID,
			TaskID:          "task-6",
			TaskName:        "Buy groceries",
			TaskDescription: "Milk, eggs, bread, vegetables",
			TaskDueDate:     "",
			TaskCompleted:   false,
			TaskCreatedAt:   now.Add(-6 * time.Hour),
			TaskUpdatedAt:   now.Add(-6 * time.Hour),
		},
		{
			TaskListID:      taskList3.TaskListID,
			TaskID:          "task-7",
			TaskName:        "Pick up dry cleaning",
			TaskDescription: "",
			TaskDueDate:     now.Add(72 * time.Hour).Format("2006-01-02"),
			TaskCompleted:   true,
			TaskCreatedAt:   now.Add(-120 * time.Hour),
			TaskUpdatedAt:   now.Add(-48 * time.Hour),
		},
	}
}

func (s *TasksServiceImpl) GetTaskLists() ([]models.TaskList, error) {
	lists := make([]models.TaskList, 0, len(s.taskLists))
	for _, list := range s.taskLists {
		lists = append(lists, list)
	}
	return lists, nil
}

func (s *TasksServiceImpl) CreateTaskList(taskList models.TaskList) (models.TaskList, error) {
	// Generate new task list ID if not provided
	if taskList.TaskListID == "" {
		taskList.TaskListID = fmt.Sprintf("list-%d", s.nextListID)
		s.nextListID++
	}

	// Add to task lists
	s.taskLists[taskList.TaskListID] = taskList
	// Initialize empty tasks list
	if s.tasks[taskList.TaskListID] == nil {
		s.tasks[taskList.TaskListID] = []models.Task{}
	}

	return taskList, nil
}

func (s *TasksServiceImpl) UpdateTaskList(taskList models.TaskList) (models.TaskList, error) {
	if _, exists := s.taskLists[taskList.TaskListID]; !exists {
		return models.TaskList{}, errors.New("task list not found")
	}

	s.taskLists[taskList.TaskListID] = taskList
	return taskList, nil
}

func (s *TasksServiceImpl) DeleteTaskList(taskListID string) error {
	if _, exists := s.taskLists[taskListID]; !exists {
		return errors.New("task list not found")
	}

	// Delete the task list and all its tasks
	delete(s.taskLists, taskListID)
	delete(s.tasks, taskListID)
	return nil
}

func (s *TasksServiceImpl) GetTasks(taskListID string) ([]models.Task, error) {
	tasks, exists := s.tasks[taskListID]
	if !exists {
		return []models.Task{}, nil
	}
	return tasks, nil
}

func (s *TasksServiceImpl) CreateTask(task models.Task) (models.Task, error) {
	// Generate new task ID if not provided
	if task.TaskID == "" {
		task.TaskID = fmt.Sprintf("task-%d", s.nextID)
		s.nextID++
	}

	// Set timestamps
	now := time.Now()
	if task.TaskCreatedAt.IsZero() {
		task.TaskCreatedAt = now
	}
	task.TaskUpdatedAt = now

	// Add to tasks list
	if s.tasks[task.TaskListID] == nil {
		s.tasks[task.TaskListID] = []models.Task{}
	}
	s.tasks[task.TaskListID] = append(s.tasks[task.TaskListID], task)

	return task, nil
}

func (s *TasksServiceImpl) UpdateTask(task models.Task) (models.Task, error) {
	tasks, exists := s.tasks[task.TaskListID]
	if !exists {
		return models.Task{}, errors.New("task list not found")
	}

	// Find and update the task
	for i, t := range tasks {
		if t.TaskID == task.TaskID {
			task.TaskUpdatedAt = time.Now()
			// Preserve created at time
			if task.TaskCreatedAt.IsZero() {
				task.TaskCreatedAt = t.TaskCreatedAt
			}
			s.tasks[task.TaskListID][i] = task
			return task, nil
		}
	}

	return models.Task{}, errors.New("task not found")
}

func (s *TasksServiceImpl) DeleteTask(taskID string) error {
	// Find the task in all task lists
	for listID, tasks := range s.tasks {
		for i, task := range tasks {
			if task.TaskID == taskID {
				// Remove task from slice
				s.tasks[listID] = append(tasks[:i], tasks[i+1:]...)
				return nil
			}
		}
	}
	return errors.New("task not found")
}

func (s *TasksServiceImpl) CompleteTask(taskID string) error {
	// Find and toggle completion status
	for listID, tasks := range s.tasks {
		for i, task := range tasks {
			if task.TaskID == taskID {
				s.tasks[listID][i].TaskCompleted = !s.tasks[listID][i].TaskCompleted
				s.tasks[listID][i].TaskUpdatedAt = time.Now()
				return nil
			}
		}
	}
	return errors.New("task not found")
}

func (s *TasksServiceImpl) DefaultTaskList() (models.TaskList, error) {
	// Return the first task list as default
	for _, list := range s.taskLists {
		return list, nil
	}
	return models.TaskList{}, errors.New("no task lists available")
}
