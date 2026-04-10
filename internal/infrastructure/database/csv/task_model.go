package csv

import (
	"OnionArch/internal/domain/task"
	"fmt"
	"time"
)

type TaskModel struct {
	ID          string `csv:"id"`
	Title       string `csv:"title"`
	Description string `csv:"description"`
	Status      string `csv:"status"`
}

func (m TaskModel) ToDomain() (*task.Task, error) {
	t, err := task.NewFromPersistence(
		m.ID,
		m.Title,
		m.Description,
		task.Status(m.Status),
		nil,
		time.Time{},
	)
	if err != nil {
		return nil, fmt.Errorf("csv row id=%q title=%q: %w", m.ID, m.Title, err)
	}
	return t, nil
}

func FromDomain(t *task.Task) TaskModel {
	return TaskModel{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status.String(),
	}
}
