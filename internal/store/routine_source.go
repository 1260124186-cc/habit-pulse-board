package store

import (
	"context"
	"errors"
	"sync"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
)

var ErrRoutineDocumentOpen = errors.New("close the current routine document before opening another")

type RoutineDocument interface {
	CheckIns() []domain.CheckIn
	Close() error
}

type RoutineSource interface {
	Open(context.Context, string) (RoutineDocument, error)
}

type MemoryRoutineSource struct {
	mu     sync.Mutex
	docs   map[string][]domain.CheckIn
	active bool
}

func NewMemoryRoutineSource(documents map[string][]domain.CheckIn) *MemoryRoutineSource {
	docs := make(map[string][]domain.CheckIn, len(documents))
	for day, checkIns := range documents {
		docs[day] = append([]domain.CheckIn(nil), checkIns...)
	}
	return &MemoryRoutineSource{docs: docs}
}

func (s *MemoryRoutineSource) Open(ctx context.Context, day string) (RoutineDocument, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return nil, ErrRoutineDocumentOpen
	}
	s.active = true
	return &memoryRoutineDocument{source: s, checkIns: append([]domain.CheckIn(nil), s.docs[day]...)}, nil
}

type memoryRoutineDocument struct {
	source   *MemoryRoutineSource
	checkIns []domain.CheckIn
	closed   bool
}

func (d *memoryRoutineDocument) CheckIns() []domain.CheckIn {
	return append([]domain.CheckIn(nil), d.checkIns...)
}

func (d *memoryRoutineDocument) Close() error {
	d.source.mu.Lock()
	defer d.source.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	d.source.active = false
	return nil
}
