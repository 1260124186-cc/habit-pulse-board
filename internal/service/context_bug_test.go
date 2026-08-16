package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

func TestCanceledCheckInsDoNotReachEitherPersistenceBoundary(t *testing.T) {
	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	ctx := context.Background()
	if _, err := habits.Create(ctx, "meditate", "Meditate", nil, 4); err != nil {
		t.Fatalf("create habit: %v", err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := habits.CheckIn(canceled, "meditate", "2026-08-16", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("service check-in error = %v, want context canceled", err)
	}

	checkIn, _ := domain.NewCheckIn("meditate", "2026-08-15", "")
	if err := repository.RecordCheckIn(canceled, checkIn); !errors.Is(err, context.Canceled) {
		t.Fatalf("repository check-in error = %v, want context canceled", err)
	}

	checkIns, err := repository.ListCheckIns(ctx, "meditate")
	if err != nil {
		t.Fatalf("list check-ins: %v", err)
	}
	if len(checkIns) != 0 {
		t.Fatalf("canceled operations persisted %d check-ins", len(checkIns))
	}
}
