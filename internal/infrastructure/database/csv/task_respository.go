package csv

import (
	"OnionArch/internal/domain/task"
	"maps"
	"os"
	"slices"
	"sync"

	"github.com/gocarina/gocsv"
)

type TaskRepository struct {
	filePath string
	mu       sync.RWMutex
	cache    map[string]*task.Task
}

func NewTaskRepository(filePath string) (task.Repository, error) {
	repo := &TaskRepository{
		filePath: filePath,
		cache:    make(map[string]*task.Task),
	}

	if err := repo.loadCache(); err != nil {
		return nil, err
	}
	return repo, nil
}

func (tr *TaskRepository) loadCache() error {
	file, err := os.OpenFile(tr.filePath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {

		}
	}(file)

	var models []TaskModel
	if err := gocsv.UnmarshalFile(file, &models); err != nil {
		if err.Error() == "EOF" {
			return nil
		}
		return err
	}

	for _, m := range models {
		d, err := m.ToDomain()
		if err != nil {
			return err
		}
		tr.cache[d.ID] = d
	}
	return nil
}

func (tr *TaskRepository) flushToDisk() error {
	file, err := os.Create(tr.filePath)
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			return
		}
	}(file)

	models := make([]TaskModel, 0, len(tr.cache))
	for _, t := range tr.cache {
		models = append(models, FromDomain(t))
	}

	return gocsv.MarshalFile(&models, file)
}

func (tr *TaskRepository) FindAll() ([]*task.Task, error) {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	return slices.Collect(maps.Values(tr.cache)), nil
}
func (tr *TaskRepository) Create(t *task.Task) error {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if _, ok := tr.cache[t.ID]; ok {
		return nil
	}
	tr.cache[t.ID] = t
	return tr.flushToDisk()

}

func (tr *TaskRepository) FindById(id string) (*task.Task, error) {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	t, ok := tr.cache[id]
	if !ok {
		return nil, task.ErrNotFound
	}
	return t, nil
}

func (tr *TaskRepository) FindByAssigneeID(userID string) ([]*task.Task, error) {
	tr.mu.RLock()
	defer tr.mu.RUnlock()

	var tasks []*task.Task
	for _, t := range tr.cache {
		if t.AssigneeId != nil && *t.AssigneeId == userID {
			tasks = append(tasks, t)
		}
	}
	return tasks, nil
}

func (tr *TaskRepository) Update(t *task.Task) error {
	tr.mu.Lock()
	defer tr.mu.Unlock()

	if _, ok := tr.cache[t.ID]; !ok {
		return task.ErrNotFound
	}
	tr.cache[t.ID] = t
	return nil
}
