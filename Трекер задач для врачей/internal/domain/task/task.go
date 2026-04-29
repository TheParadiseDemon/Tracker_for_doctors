package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

// ScheduleType defines the recurrence pattern of a task.
type ScheduleType string

const (
	ScheduleDaily         ScheduleType = "daily"
	ScheduleMonthly       ScheduleType = "monthly"
	ScheduleSpecificDates ScheduleType = "specific_dates"
	ScheduleEvenOdd       ScheduleType = "even_odd"
)

// Parity is used with ScheduleEvenOdd to select even or odd days of the month.
type Parity string

const (
	ParityEven Parity = "even"
	ParityOdd  Parity = "odd"
)

func (p Parity) Valid() bool {
	return p == ParityEven || p == ParityOdd
}

// Schedule holds the recurrence configuration for a task.
// Only the fields relevant to the chosen Type are populated.
//
// daily:
//
//	EveryNDays >= 1, StartDate required, EndDate optional.
//
// monthly:
//
//	DaysOfMonth (1–30, non-empty), StartDate required, EndDate optional.
//
// specific_dates:
//
//	Dates (non-empty list of future-or-today dates). StartDate/EndDate not used.
//
// even_odd:
//
//	Parity required, StartDate required, EndDate optional.
type Schedule struct {
	Type ScheduleType `json:"type"`

	// daily
	EveryNDays int `json:"every_n_days,omitempty"`

	// monthly
	DaysOfMonth []int `json:"days_of_month,omitempty"`

	// specific_dates
	Dates []time.Time `json:"dates,omitempty"`

	// even_odd
	Parity Parity `json:"parity,omitempty"`

	// shared range (not used for specific_dates)
	StartDate *time.Time `json:"start_date,omitempty"`
	EndDate   *time.Time `json:"end_date,omitempty"`
}

type Task struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      Status     `json:"status"`
	Schedule    *Schedule  `json:"schedule,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}