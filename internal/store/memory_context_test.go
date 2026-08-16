package store

import (
	"context"
	"errors"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
)

func TestRecordCheckInDoesNotPersistWhenCanceledWhileWaitingForLock(t *testing.T) {
	repository := NewMemoryRepository()
	habit, err := domain.NewHabit("meditate", "Meditate", nil, 4)
	if err != nil {
		t.Fatalf("create habit value: %v", err)
	}
	if err := repository.CreateHabit(context.Background(), habit); err != nil {
		t.Fatalf("create habit: %v", err)
	}
	checkIn, err := domain.NewCheckIn("meditate", "2026-08-16", "")
	if err != nil {
		t.Fatalf("create check-in value: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repository.mu.Lock()
	result := make(chan error, 1)
	go func() {
		result <- repository.RecordCheckIn(ctx, checkIn)
	}()
	cancel()
	repository.mu.Unlock()

	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("record check-in error = %v, want context canceled", err)
	}

	checkIns, err := repository.ListCheckIns(context.Background(), "meditate")
	if err != nil {
		t.Fatalf("list check-ins: %v", err)
	}
	if len(checkIns) != 0 {
		t.Fatalf("canceled operation persisted %d check-ins", len(checkIns))
	}
}
