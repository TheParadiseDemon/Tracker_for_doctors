package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Schedule:    normalized.Schedule,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	return s.repo.Create(ctx, model)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Schedule:    normalized.Schedule,
		UpdatedAt:   s.now(),
	}

	return s.repo.Update(ctx, model)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

// ── validation helpers ────────────────────────────────────────────────────────

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}
	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if err := validateSchedule(input.Schedule); err != nil {
		return CreateInput{}, err
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if err := validateSchedule(input.Schedule); err != nil {
		return UpdateInput{}, err
	}

	return input, nil
}

// validateSchedule checks the schedule configuration is self-consistent.
// nil schedule is valid (task has no recurrence).
func validateSchedule(s *taskdomain.Schedule) error {
	if s == nil {
		return nil
	}

	switch s.Type {
	case taskdomain.ScheduleDaily:
		if s.EveryNDays < 1 {
			return fmt.Errorf("%w: every_n_days must be >= 1 for daily schedule", ErrInvalidInput)
		}
		if s.StartDate == nil {
			return fmt.Errorf("%w: start_date is required for daily schedule", ErrInvalidInput)
		}
		if s.EndDate != nil && !s.EndDate.After(*s.StartDate) {
			return fmt.Errorf("%w: end_date must be after start_date", ErrInvalidInput)
		}

	case taskdomain.ScheduleMonthly:
		if len(s.DaysOfMonth) == 0 {
			return fmt.Errorf("%w: days_of_month must not be empty for monthly schedule", ErrInvalidInput)
		}
		for _, d := range s.DaysOfMonth {
			if d < 1 || d > 31 {
				return fmt.Errorf("%w: each day_of_month must be between 1 and 31, got %d", ErrInvalidInput, d)
			}
		}
		if s.StartDate == nil {
			return fmt.Errorf("%w: start_date is required for monthly schedule", ErrInvalidInput)
		}
		if s.EndDate != nil && !s.EndDate.After(*s.StartDate) {
			return fmt.Errorf("%w: end_date must be after start_date", ErrInvalidInput)
		}

	case taskdomain.ScheduleSpecificDates:
		if len(s.Dates) == 0 {
			return fmt.Errorf("%w: dates must not be empty for specific_dates schedule", ErrInvalidInput)
		}

	case taskdomain.ScheduleEvenOdd:
		if !s.Parity.Valid() {
			return fmt.Errorf("%w: parity must be 'even' or 'odd' for even_odd schedule", ErrInvalidInput)
		}
		if s.StartDate == nil {
			return fmt.Errorf("%w: start_date is required for even_odd schedule", ErrInvalidInput)
		}
		if s.EndDate != nil && !s.EndDate.After(*s.StartDate) {
			return fmt.Errorf("%w: end_date must be after start_date", ErrInvalidInput)
		}

	default:
		return fmt.Errorf("%w: unknown schedule type %q", ErrInvalidInput, s.Type)
	}

	return nil
}