package types

import "errors"

type TaskID int64

type Priority string

const (
	Low    Priority = "low"
	Normal Priority = "normal"
	High   Priority = "high"
)

type Task struct {
	ID        TaskID   `json:"id"`
	Title     string   `json:"title"`
	Priority  Priority `json:"priority"`
	Completed bool     `json:"completed"`
}

type Filter struct {
	Priority  *Priority
	Completed *bool
}

type ErrorBody struct {
	Error string `json:"error"`
}

type TaskError string

const (
	InvalidTitle    TaskError = "InvalidTitle"
	InvalidPriority TaskError = "InvalidPriority"
	TaskNotFound    TaskError = "TaskNotFound"
	IDExhausted     TaskError = "IDExhausted"
)

func (e TaskError) Error() string { return string(e) }

var ErrNotFound = errors.New("TaskNotFound")
