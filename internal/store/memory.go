package store

import (
	"context"
	"errors"
	"sort"
	"sync"

	"github.com/1260124186-cc/habit-pulse-board/internal/domain"
)

var (
	ErrHabitExists   = errors.New("habit already exists")
	ErrHabitNotFound = errors.New("habit not found")
	ErrCheckInExists = errors.New("habit is already checked in for this day")
)

type MemoryRepository struct {
	mu       sync.RWMutex
	habits   map[string]domain.Habit
	checkIns map[string]domain.CheckIn
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		habits:   make(map[string]domain.Habit),
		checkIns: make(map[string]domain.CheckIn),
	}
}

func (r *MemoryRepository) CreateHabit(ctx context.Context, habit domain.Habit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.habits[habit.ID]; exists {
		return ErrHabitExists
	}
	r.habits[habit.ID] = habit.Clone()
	return nil
}

func (r *MemoryRepository) ListHabits(ctx context.Context) ([]domain.Habit, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	habits := make([]domain.Habit, 0, len(r.habits))
	for _, habit := range r.habits {
		habits = append(habits, habit.Clone())
	}
	sort.Slice(habits, func(i, j int) bool { return habits[i].ID < habits[j].ID })
	return habits, nil
}

func (r *MemoryRepository) UpdateHabit(ctx context.Context, habit domain.Habit) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.habits[habit.ID]; !exists {
		return ErrHabitNotFound
	}
	r.habits[habit.ID] = habit.Clone()
	return nil
}

func (r *MemoryRepository) RecordCheckIn(ctx context.Context, checkIn domain.CheckIn) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := r.habits[checkIn.HabitID]; !exists {
		return ErrHabitNotFound
	}
	if _, exists := r.checkIns[checkIn.Key()]; exists {
		return ErrCheckInExists
	}
	r.checkIns[checkIn.Key()] = checkIn
	return nil
}

// DeleteCheckIn 撤销一次打卡写入。客户端在响应送达前取消请求时调用，
// 保证被放弃的操作不会留在看板里。删除按 habitID+day 定位，幂等：记录不存在时也返回 nil。
func (r *MemoryRepository) DeleteCheckIn(ctx context.Context, checkIn domain.CheckIn) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.checkIns, checkIn.Key())
	return nil
}

func (r *MemoryRepository) ListCheckIns(ctx context.Context, habitID string) ([]domain.CheckIn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	checkIns := make([]domain.CheckIn, 0)
	for _, checkIn := range r.checkIns {
		if habitID == "" || checkIn.HabitID == habitID {
			checkIns = append(checkIns, checkIn)
		}
	}
	sort.Slice(checkIns, func(i, j int) bool {
		if checkIns[i].HabitID == checkIns[j].HabitID {
			return checkIns[i].Day < checkIns[j].Day
		}
		return checkIns[i].HabitID < checkIns[j].HabitID
	})
	return checkIns, nil
}
