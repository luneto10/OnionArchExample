package task

type Repository interface {
	Create(t *Task) error
	FindById(id string) (*Task, error)
	FindAll() ([]*Task, error)
	Update(t *Task) error
}
