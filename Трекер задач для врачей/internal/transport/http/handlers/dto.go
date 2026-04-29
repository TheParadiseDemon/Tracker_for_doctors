package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// ── request DTOs ──────────────────────────────────────────────────────────────

// scheduleDTO is the JSON representation of a recurrence schedule.
// All fields except Type are optional and depend on the chosen type.
//
// Examples:
//
//	{"type":"daily","every_n_days":1,"start_date":"2026-05-01"}
//	{"type":"monthly","days_of_month":[1,15],"start_date":"2026-05-01"}
//	{"type":"specific_dates","dates":["2026-05-01","2026-06-15"]}
//	{"type":"even_odd","parity":"even","start_date":"2026-05-01"}
type scheduleDTO struct {
	Type        taskdomain.ScheduleType `json:"type"`
	EveryNDays  int                     `json:"every_n_days,omitempty"`
	DaysOfMonth []int                   `json:"days_of_month,omitempty"`
	Dates       []string                `json:"dates,omitempty"` // "YYYY-MM-DD"
	Parity      taskdomain.Parity       `json:"parity,omitempty"`
	StartDate   string                  `json:"start_date,omitempty"` // "YYYY-MM-DD"
	EndDate     string                  `json:"end_date,omitempty"`   // "YYYY-MM-DD"
}

type taskMutationDTO struct {
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Schedule    *scheduleDTO `json:"schedule,omitempty"`
}

// ── response DTOs ─────────────────────────────────────────────────────────────

type scheduleResponseDTO struct {
	Type        taskdomain.ScheduleType `json:"type"`
	EveryNDays  int                     `json:"every_n_days,omitempty"`
	DaysOfMonth []int                   `json:"days_of_month,omitempty"`
	Dates       []string                `json:"dates,omitempty"`
	Parity      taskdomain.Parity       `json:"parity,omitempty"`
	StartDate   string                  `json:"start_date,omitempty"`
	EndDate     string                  `json:"end_date,omitempty"`
}

type taskDTO struct {
	ID          int64                `json:"id"`
	Title       string               `json:"title"`
	Description string               `json:"description"`
	Status      taskdomain.Status    `json:"status"`
	Schedule    *scheduleResponseDTO `json:"schedule,omitempty"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

const dateLayout = "2006-01-02"

func newTaskDTO(task *taskdomain.Task) taskDTO {
	dto := taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	if task.Schedule != nil {
		dto.Schedule = domainScheduleToDTO(task.Schedule)
	}

	return dto
}

func domainScheduleToDTO(s *taskdomain.Schedule) *scheduleResponseDTO {
	r := &scheduleResponseDTO{
		Type:        s.Type,
		EveryNDays:  s.EveryNDays,
		DaysOfMonth: s.DaysOfMonth,
		Parity:      s.Parity,
	}

	for _, d := range s.Dates {
		r.Dates = append(r.Dates, d.Format(dateLayout))
	}
	if s.StartDate != nil {
		r.StartDate = s.StartDate.Format(dateLayout)
	}
	if s.EndDate != nil {
		r.EndDate = s.EndDate.Format(dateLayout)
	}

	return r
}

// scheduleDTOToDomain converts the incoming request DTO to a domain Schedule.
// Returns nil if dto is nil.
func scheduleDTOToDomain(dto *scheduleDTO) (*taskdomain.Schedule, error) {
	if dto == nil {
		return nil, nil
	}

	s := &taskdomain.Schedule{
		Type:        dto.Type,
		EveryNDays:  dto.EveryNDays,
		DaysOfMonth: dto.DaysOfMonth,
		Parity:      dto.Parity,
	}

	for _, raw := range dto.Dates {
		t, err := time.Parse(dateLayout, raw)
		if err != nil {
			return nil, errorf("invalid date %q in dates: expected YYYY-MM-DD", raw)
		}
		// time.Parse can silently overflow invalid dates (e.g. Feb 30 → Mar 2).
		// Re-format and compare to catch such cases.
		if t.Format(dateLayout) != raw {
			return nil, errorf("invalid date %q in dates: day does not exist in that month", raw)
		}
		s.Dates = append(s.Dates, t.UTC())
	}

	if dto.StartDate != "" {
		t, err := time.Parse(dateLayout, dto.StartDate)
		if err != nil {
			return nil, errorf("invalid start_date %q: expected YYYY-MM-DD", dto.StartDate)
		}
		utc := t.UTC()
		s.StartDate = &utc
	}

	if dto.EndDate != "" {
		t, err := time.Parse(dateLayout, dto.EndDate)
		if err != nil {
			return nil, errorf("invalid end_date %q: expected YYYY-MM-DD", dto.EndDate)
		}
		utc := t.UTC()
		s.EndDate = &utc
	}

	return s, nil
}