package todolist

import (
	"errors"
	"testing"
)

func TestAddCompleteListRemoveAndIDs(t *testing.T) {
	l := New()
	task, err := l.AddTask("  Buy milk  ")
	if err != nil || task != (Task{ID: 1, Title: "Buy milk"}) {
		t.Fatalf("AddTask() = %#v, %v", task, err)
	}
	task, err = l.CompleteTask(1)
	if err != nil || !task.Completed {
		t.Fatalf("CompleteTask() = %#v, %v", task, err)
	}
	listed := l.ListTasks()
	if len(listed) != 1 || listed[0] != task {
		t.Fatalf("ListTasks() = %#v", listed)
	}
	listed[0].Title = "changed"
	if l.ListTasks()[0].Title != "Buy milk" {
		t.Fatal("ListTasks returned an alias of internal state")
	}
	if err := l.RemoveTask(1); err != nil {
		t.Fatal(err)
	}
	task, err = l.AddTask("Second")
	if err != nil || task.ID != 2 {
		t.Fatalf("second task = %#v, %v", task, err)
	}
}

func TestErrors(t *testing.T) {
	l := New()
	if _, err := l.AddTask(" \t\n "); !errors.Is(err, ErrEmptyTitle) {
		t.Fatalf("AddTask error = %v", err)
	}
	if _, err := l.CompleteTask(1); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("CompleteTask error = %v", err)
	}
	if err := l.RemoveTask(1); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("RemoveTask error = %v", err)
	}
}
