package task

import (
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID          string
	Title       string
	Description string
	Status      Status
	AssigneeId  *string
	CreatedAt   time.Time
}

func New(title string, description string) (*Task, error) {
	if title == "" {
		return nil, ErrTitleEmpty
	}

	return &Task{
		ID:          uuid.NewString(),
		Title:       title,
		Description: description,
		Status:      StatusTodo,
		CreatedAt:   time.Now(),
	}, nil
}

func NewFromPersistence(id, title, description string, status Status, assigneeId *string, createdAt time.Time) (*Task, error) {
	if id == "" {
		return nil, ErrIDEmpty
	}
	if title == "" {
		return nil, ErrTitleEmpty
	}
	if !status.IsValid() {
		return nil, ErrInvalidStatusValue
	}
	return &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Status:      status,
		AssigneeId:  assigneeId,
		CreatedAt:   createdAt,
	}, nil
}

func (t *Task) MarkInProgress() error {
	if t.Status == StatusDone {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusInProgress
	return nil
}

func (t *Task) Assign(userId string) error {
	if userId == "" {
		return ErrEmptyAssigneeID
	}

	t.AssigneeId = &userId
	return nil
}
