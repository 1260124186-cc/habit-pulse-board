package service

import (
	"context"
	"time"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

type DashboardService struct {
	repository store.Repository
}

func NewDashboardService(repository store.Repository) *DashboardService {
	return &DashboardService{repository: repository}
}

func (s *DashboardService) Build(ctx context.Context, day string) (domain.Dashboard, error) {
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return domain.Dashboard{}, domain.ErrInvalidCheckIn
	}
	habits, err := s.repository.ListHabits(ctx)
	if err != nil {
		return domain.Dashboard{}, err
	}
	checkIns, err := s.repository.ListCheckIns(ctx, "")
	if err != nil {
		return domain.Dashboard{}, err
	}

	completedToday := make(map[string]bool)
	weeklyCounts := make(map[string]int)
	weekStart := monday(day)
	for _, checkIn := range checkIns {
		if checkIn.Day == day {
			completedToday[checkIn.HabitID] = true
		}
		if checkIn.Day >= weekStart && checkIn.Day <= day {
			weeklyCounts[checkIn.HabitID]++
		}
	}

	report := domain.Dashboard{Day: day, Total: len(habits), Habits: make([]domain.HabitProgress, 0, len(habits))}
	for _, habit := range habits {
		progress := domain.HabitProgress{
			HabitID:        habit.ID,
			HabitName:      habit.Name,
			Completed:      completedToday[habit.ID],
			WeeklyTarget:   habit.WeeklyTarget,
			WeeklyComplete: weeklyCounts[habit.ID],
		}
		if progress.Completed {
			report.Completed++
		}
		report.Habits = append(report.Habits, progress)
	}
	return report, nil
}

func monday(day string) string {
	date, _ := time.Parse("2006-01-02", day)
	offset := (int(date.Weekday()) + 6) % 7
	return date.AddDate(0, 0, -offset).Format("2006-01-02")
}
