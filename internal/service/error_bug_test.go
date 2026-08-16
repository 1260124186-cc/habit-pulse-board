package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

func TestDuplicateCheckInIsRejectedByServiceAndStore(t *testing.T) {
	ctx := context.Background()
	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	if _, err := habits.Create(ctx, "journal", "Write journal", nil, 4); err != nil {
		t.Fatalf("create habit: %v", err)
	}
	if _, err := habits.CheckIn(ctx, "journal", "2026-08-16", "first entry"); err != nil {
		t.Fatalf("first check-in: %v", err)
	}
	if _, err := habits.CheckIn(ctx, "journal", "2026-08-16", "second entry"); !errors.Is(err, store.ErrCheckInExists) {
		t.Fatalf("service duplicate error = %v, want duplicate check-in error", err)
	}
}
