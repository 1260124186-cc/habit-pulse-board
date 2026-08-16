package domain

type HabitProgress struct {
	HabitID        string `json:"habitId"`
	HabitName      string `json:"habitName"`
	Completed      bool   `json:"completed"`
	WeeklyTarget   int    `json:"weeklyTarget"`
	WeeklyComplete int    `json:"weeklyComplete"`
}

type Dashboard struct {
	Day       string          `json:"day"`
	Completed int             `json:"completed"`
	Total     int             `json:"total"`
	Habits    []HabitProgress `json:"habits"`
}
