package application

import (
	"OnionArch/internal/application/dto"
	"OnionArch/internal/application/mapper"
	"OnionArch/internal/domain/task"
)

type TaskService struct {
	taskRepo task.Repository
}

func NewTaskService(taskRepo task.Repository) *TaskService {
	return &TaskService{
		taskRepo: taskRepo,
	}
}

func (s *TaskService) FindAll() ([]*dto.TaskResponse, error) {
	tasks, err := s.taskRepo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.TaskResponse, len(tasks))
	for i, t := range tasks {
		responses[i] = mapper.TaskEntityToDto(t)
	}

	return responses, nil
}

// GetTaskById get a task by its id
func (s *TaskService) GetTaskById(taskId string) (*dto.TaskResponse, error) {
	t, err := s.taskRepo.FindById(taskId)
	if err != nil {
		return nil, err
	}
	return mapper.TaskEntityToDto(t), nil
}

// CreateTask Create Task
func (s *TaskService) CreateTask(t dto.CreateTaskRequest) error {
	newTask, err := task.New(t.Title, t.Description)
	if err != nil {
		return err
	}
	return s.taskRepo.Create(newTask)
}

// AssignTaskToUser  assign a task to the user
//func (s *TaskService) AssignTaskToUser(taskId, userId string) error {
//	if _, err := s.userRepo.FindById(userId); err != nil {
//		return err
//	}
//
//	t, err := s.taskRepo.FindById(taskId)
//	if err != nil {
//		return err
//	}
//
//	if err = t.Assign(userId); err != nil {
//		return err
//	}
//
//	return s.taskRepo.Update(t)
//}

// UpdateTaskDescription allows changing the details of a task
func (s *TaskService) UpdateTaskDescription(taskId string, newDesc string) error {
	t, err := s.taskRepo.FindById(taskId)
	if err != nil {
		return err
	}

	t.Description = newDesc
	return s.taskRepo.Update(t)
}
