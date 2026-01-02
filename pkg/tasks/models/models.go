package models

import "time"

type TaskList struct {
	TaskListName string
	TaskListID   string
}

type Task struct {
	TaskListID      string
	TaskName        string
	TaskID          string
	TaskDescription string
	TaskDueDate     string
	TaskCompleted   bool
	TaskCreatedAt   time.Time
	TaskUpdatedAt   time.Time
}
