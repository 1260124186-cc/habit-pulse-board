package store_test

import (
	"context"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

func TestHabitTagsStayStableAcrossConstructionAndStorage(t *testing.T) {
	ctx := context.Background()
	inputTags := []string{" Focus "}
	habit, err := domain.NewHabit("read", "Read", inputTags, 5)
	if err != nil {
		t.Fatalf("new habit: %v", err)
	}
	inputTags[0] = "changed-by-caller"
	if got := habit.Tags[0]; got != "focus" {
		t.Fatalf("habit tag changed with caller input: %q", got)
	}

	repository := store.NewMemoryRepository()
	if err := repository.CreateHabit(ctx, habit); err != nil {
		t.Fatalf("save habit: %v", err)
	}
	habit.Tags[0] = "changed-after-save"
	saved, err := repository.ListHabits(ctx)
	if err != nil {
		t.Fatalf("list habits: %v", err)
	}
	if got := saved[0].Tags[0]; got != "focus" {
		t.Fatalf("saved habit tag changed after save: %q", got)
	}
}
