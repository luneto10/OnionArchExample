package user

import "errors"

var (
	ErrInvalidEmail = errors.New("invalid email address")
	ErrNotFound     = errors.New("user not found")
)
