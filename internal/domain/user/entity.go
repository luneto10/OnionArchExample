package user

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        string
	Name      string
	Email     string
	CreatedAt time.Time
}

func New(name, email string) (*User, error) {
	if email == "" {
		return nil, ErrInvalidEmail
	}

	return &User{
		ID:        uuid.NewString(),
		Name:      name,
		Email:     email,
		CreatedAt: time.Now(),
	}, nil
}
