package store

import (
	"math"
	"task-board/types"
	"testing"
)

func TestInsertExhaustionDoesNotChangeState(t *testing.T) {
	s := NewWithNextID(types.TaskID(math.MaxInt64))
	last, err := s.Insert(types.Task{Title: "last", Priority: types.Normal})
	if err != nil || last.ID != types.TaskID(math.MaxInt64) {
		t.Fatalf("last insert: task=%+v err=%v", last, err)
	}
	before := s.FindAll(types.Filter{})
	if _, err = s.Insert(types.Task{Title: "overflow", Priority: types.Normal}); err != types.IDExhausted {
		t.Fatalf("want IDExhausted, got %v", err)
	}
	after := s.FindAll(types.Filter{})
	if len(before) != len(after) || len(after) != 1 || before[0] != after[0] {
		t.Fatalf("state changed: before=%v after=%v", before, after)
	}
}
