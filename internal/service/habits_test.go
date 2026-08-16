package service_test

import (
	"context"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

func TestCreateCheckInAndBuildDashboard(t *testing.T) {
	t.Parallel()
	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	dashboard := service.NewDashboardService(repository)
	ctx := context.Background()

	if _, err := habits.Create(ctx, "read", "Read a chapter", []string{"Focus"}, 5); err != nil {
		t.Fatalf("create habit: %v", err)
	}
	if _, err := habits.CheckIn(ctx, "read", "2026-08-16", "finished chapter 3"); err != nil {
		t.Fatalf("check in: %v", err)
	}

	report, err := dashboard.Build(ctx, "2026-08-16")
	if err != nil {
		t.Fatalf("build dashboard: %v", err)
	}
	if report.Completed != 1 || report.Total != 1 {
		t.Fatalf("dashboard totals = %d/%d, want 1/1", report.Completed, report.Total)
	}
	if got := report.Habits[0].WeeklyComplete; got != 1 {
		t.Fatalf("weekly completion = %d, want 1", got)
	}
}

func TestSetWeeklyTargetChangesDashboard(t *testing.T) {
	t.Parallel()
	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	dashboard := service.NewDashboardService(repository)
	ctx := context.Background()

	if _, err := habits.Create(ctx, "walk", "Walk outside", nil, 3); err != nil {
		t.Fatalf("create habit: %v", err)
	}
	if _, err := habits.SetWeeklyTarget(ctx, "walk", 6); err != nil {
		t.Fatalf("set target: %v", err)
	}
	report, err := dashboard.Build(ctx, "2026-08-16")
	if err != nil {
		t.Fatalf("build dashboard: %v", err)
	}
	if got := report.Habits[0].WeeklyTarget; got != 6 {
		t.Fatalf("weekly target = %d, want 6", got)
	}
}
