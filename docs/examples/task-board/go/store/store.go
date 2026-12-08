package store

import (
	"sync"
	"task-board/types"
)

type Store struct {
	mu    sync.RWMutex
	tasks []types.Task
	next  types.TaskID
}

func New() *Store { return &Store{tasks: make([]types.Task, 0), next: 1} }

// NewWithNextID permits exercising exhaustion at the representable boundary.
func NewWithNextID(next types.TaskID) *Store { return &Store{tasks: make([]types.Task, 0), next: next} }
func (s *Store) Insert(t types.Task) (types.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.next <= 0 {
		return types.Task{}, types.IDExhausted
	}
	t.ID = s.next
	s.tasks = append(s.tasks, t)
	if s.next == types.TaskID(1<<63-1) {
		s.next = 0
	} else {
		s.next++
	}
	return t, nil
}
func (s *Store) FindByID(id types.TaskID) (types.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.tasks {
		if t.ID == id {
			return t, true
		}
	}
	return types.Task{}, false
}
func (s *Store) FindAll(f types.Filter) []types.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]types.Task, 0)
	for _, t := range s.tasks {
		if f.Priority != nil && t.Priority != *f.Priority {
			continue
		}
		if f.Completed != nil && t.Completed != *f.Completed {
			continue
		}
		out = append(out, t)
	}
	return out
}
func (s *Store) Save(t types.Task) (types.Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, v := range s.tasks {
		if v.ID == t.ID {
			s.tasks[i] = t
			return t, true
		}
	}
	return types.Task{}, false
}
func (s *Store) Delete(id types.TaskID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return true
		}
	}
	return false
}
