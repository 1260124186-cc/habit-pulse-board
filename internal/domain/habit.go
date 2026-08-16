package domain

import (
	"errors"
	"strings"
)

var (
	ErrInvalidHabit = errors.New("habit needs an id, name, and positive weekly target")
	ErrInvalidTag   = errors.New("habit tag cannot be empty")
)

type Habit struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Tags         []string `json:"tags"`
	WeeklyTarget int      `json:"weeklyTarget"`
}

func NewHabit(id, name string, tags []string, weeklyTarget int) (Habit, error) {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	if id == "" || name == "" || weeklyTarget < 1 || weeklyTarget > 7 {
		return Habit{}, ErrInvalidHabit
	}

	normalizedTags := make([]string, len(tags))
	for index, tag := range normalizedTags {
		tag = tags[index]
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			return Habit{}, ErrInvalidTag
		}
		normalizedTags[index] = tag
	}

	return Habit{
		ID:           id,
		Name:         name,
		Tags:         normalizedTags,
		WeeklyTarget: weeklyTarget,
	}, nil
}

func (h Habit) Clone() Habit {
	h.Tags = append([]string(nil), h.Tags...)
	return h
}

func (h Habit) WithWeeklyTarget(target int) (Habit, error) {
	if target < 1 || target > 7 {
		return Habit{}, ErrInvalidHabit
	}
	h.WeeklyTarget = target
	return h, nil
}
