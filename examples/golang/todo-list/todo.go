package todolist

import (
	"errors"
	"strings"
	"unicode"
)

type TaskID int64

type Task struct {
	ID        TaskID
	Title     string
	Completed bool
}

var (
	ErrEmptyTitle  = errors.New("empty title")
	ErrTaskNotFound = errors.New("task not found")
)

type TodoList struct {
	tasks      []Task
	nextID     TaskID
}

func New() *TodoList { return &TodoList{nextID: 1} }

func (l *TodoList) AddTask(title string) (Task, error) {
	normalized := strings.TrimFunc(title, unicode.IsSpace)
	if normalized == "" {
		return Task{}, ErrEmptyTitle
	}
	task := Task{ID: l.nextID, Title: normalized}
	l.tasks = append(l.tasks, task)
	l.nextID++
	return task, nil
}

func (l *TodoList) ListTasks() []Task {
	return append([]Task(nil), l.tasks...)
}

func (l *TodoList) CompleteTask(id TaskID) (Task, error) {
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks[i].Completed = true
			return l.tasks[i], nil
		}
	}
	return Task{}, ErrTaskNotFound
}

func (l *TodoList) RemoveTask(id TaskID) error {
	for i := range l.tasks {
		if l.tasks[i].ID == id {
			l.tasks = append(l.tasks[:i], l.tasks[i+1:]...)
			return nil
		}
	}
	return ErrTaskNotFound
}
