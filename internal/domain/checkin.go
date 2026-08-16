package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrInvalidCheckIn = errors.New("check-in needs a habit id and ISO date")

type CheckIn struct {
	HabitID string `json:"habitId"`
	Day     string `json:"day"`
	Note    string `json:"note"`
}

func NewCheckIn(habitID, day, note string) (CheckIn, error) {
	habitID = strings.TrimSpace(habitID)
	day = strings.TrimSpace(day)
	if habitID == "" {
		return CheckIn{}, ErrInvalidCheckIn
	}
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return CheckIn{}, ErrInvalidCheckIn
	}
	return CheckIn{HabitID: habitID, Day: day, Note: strings.TrimSpace(note)}, nil
}

func (c CheckIn) Key() string {
	return c.HabitID + ":" + c.Day
}
