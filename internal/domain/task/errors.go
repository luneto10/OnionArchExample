package task

import "errors"

var (
	ErrIDEmpty                 = errors.New("task id cannot be empty")
	ErrTitleEmpty              = errors.New("task title cannot be empty")
	ErrInvalidStatusValue      = errors.New("invalid task status value")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
	ErrNotFound                = errors.New("task not found")
	ErrEmptyAssigneeID         = errors.New("task assignee id cannot be empty")
)
