package store

import (
	"context"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
)

type Repository interface {
	CreateHabit(context.Context, domain.Habit) error
	ListHabits(context.Context) ([]domain.Habit, error)
	UpdateHabit(context.Context, domain.Habit) error
	RecordCheckIn(context.Context, domain.CheckIn) error
	DeleteCheckIn(context.Context, domain.CheckIn) error
	ListCheckIns(context.Context, string) ([]domain.CheckIn, error)
}
