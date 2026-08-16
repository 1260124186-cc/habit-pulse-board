package service_test

import (
	"context"
	"testing"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
	"github.com/1260124186-cc/habit-pulse-board/internal/service"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

func TestRoutineImportClosesEachDailyDocument(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repository := store.NewMemoryRepository()
	habits := service.NewHabitService(repository)
	if _, err := habits.Create(ctx, "stretch", "Morning stretch", nil, 5); err != nil {
		t.Fatalf("create habit: %v", err)
	}

	first, _ := domain.NewCheckIn("stretch", "2026-08-15", "")
	second, _ := domain.NewCheckIn("stretch", "2026-08-16", "")
	source := store.NewMemoryRoutineSource(map[string][]domain.CheckIn{
		"2026-08-15": {first},
		"2026-08-16": {second},
	})
	importer := service.NewRoutineImportService(repository, source)
	if err := importer.ImportDays(ctx, []string{"2026-08-15", "2026-08-16"}); err != nil {
		t.Fatalf("import routine days: %v", err)
	}

	checkIns, err := repository.ListCheckIns(ctx, "stretch")
	if err != nil {
		t.Fatalf("list imported check-ins: %v", err)
	}
	if len(checkIns) != 2 {
		t.Fatalf("imported %d check-ins, want 2", len(checkIns))
	}
}
