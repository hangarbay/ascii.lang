package service

import (
	"strings"
	"task-board/store"
	"task-board/types"
	"unicode"
)

type Service struct{ repo *store.Store }

func New(repo *store.Store) *Service { return &Service{repo: repo} }
func (s *Service) CreateTask(title, priority string) (types.Task, error) {
	title = strings.TrimFunc(title, unicode.IsSpace)
	if title == "" {
		return types.Task{}, types.InvalidTitle
	}
	p := types.Priority(strings.ToLower(priority))
	if p != types.Low && p != types.Normal && p != types.High {
		return types.Task{}, types.InvalidPriority
	}
	return s.repo.Insert(types.Task{Title: title, Priority: p})
}
func (s *Service) ListTasks(f types.Filter) []types.Task { return s.repo.FindAll(f) }
func (s *Service) CompleteTask(id types.TaskID) (types.Task, error) {
	t, ok := s.repo.FindByID(id)
	if !ok {
		return types.Task{}, types.TaskNotFound
	}
	t.Completed = true
	t, ok = s.repo.Save(t)
	if !ok {
		return types.Task{}, types.TaskNotFound
	}
	return t, nil
}
func (s *Service) DeleteTask(id types.TaskID) error {
	if !s.repo.Delete(id) {
		return types.TaskNotFound
	}
	return nil
}
