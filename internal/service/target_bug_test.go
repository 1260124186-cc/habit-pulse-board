package service_test

import (
	"context"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

func TestTargetUpdateReturnsAndPersistsTheSameNewValue(t *testing.T) {
	ctx := context.Background()
	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	dashboard := service.NewDashboardService(repository)
	if _, err := habits.Create(ctx, "hydrate", "Drink water", nil, 3); err != nil {
		t.Fatalf("create habit: %v", err)
	}

	updated, err := habits.SetWeeklyTarget(ctx, "hydrate", 6)
	if err != nil {
		t.Fatalf("set target: %v", err)
	}
	if updated.WeeklyTarget != 6 {
		t.Fatalf("returned weekly target = %d, want 6", updated.WeeklyTarget)
	}
	report, err := dashboard.Build(ctx, "2026-08-16")
	if err != nil {
		t.Fatalf("build dashboard: %v", err)
	}
	if got := report.Habits[0].WeeklyTarget; got != 6 {
		t.Fatalf("dashboard weekly target = %d, want 6", got)
	}
}
