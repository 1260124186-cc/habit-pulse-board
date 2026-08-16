package service

import (
	"context"
	"errors"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
	"github.com/1260124186-cc/habit-pulse-board/internal/store"
)

type HabitService struct {
	repository store.Repository
}

func NewHabitService(repository store.Repository) *HabitService {
	return &HabitService{repository: repository}
}

func (s *HabitService) Create(ctx context.Context, id, name string, tags []string, weeklyTarget int) (domain.Habit, error) {
	habit, err := domain.NewHabit(id, name, tags, weeklyTarget)
	if err != nil {
		return domain.Habit{}, err
	}
	if err := s.repository.CreateHabit(ctx, habit); err != nil {
		return domain.Habit{}, err
	}
	return habit.Clone(), nil
}

func (s *HabitService) List(ctx context.Context) ([]domain.Habit, error) {
	return s.repository.ListHabits(ctx)
}

func (s *HabitService) SetWeeklyTarget(ctx context.Context, id string, target int) (domain.Habit, error) {
	habits, err := s.repository.ListHabits(ctx)
	if err != nil {
		return domain.Habit{}, err
	}
	for _, habit := range habits {
		if habit.ID != id {
			continue
		}
		updated, err := habit.WithWeeklyTarget(target)
		if err != nil {
			return domain.Habit{}, err
		}
		if err := s.repository.UpdateHabit(ctx, updated); err != nil {
			return domain.Habit{}, err
		}
		return updated, nil
	}
	return domain.Habit{}, store.ErrHabitNotFound
}

func (s *HabitService) CheckIn(ctx context.Context, id, day, note string) (domain.CheckIn, error) {
	checkIn, err := domain.NewCheckIn(id, day, note)
	if err != nil {
		return domain.CheckIn{}, err
	}
	if err := s.repository.RecordCheckIn(ctx, checkIn); err != nil {
		return domain.CheckIn{}, err
	}
	return checkIn, nil
}

// RevertCheckIn 撤销一次已写入的打卡。当客户端在响应送达前取消请求时调用，
// 让被放弃的操作不留痕。记录不存在时视为已撤销，返回 nil。
func (s *HabitService) RevertCheckIn(ctx context.Context, id, day string) error {
	checkIn, err := domain.NewCheckIn(id, day, "")
	if err != nil {
		return err
	}
	return s.repository.DeleteCheckIn(ctx, checkIn)
}

func IsNotFound(err error) bool {
	return errors.Is(err, store.ErrHabitNotFound)
}
