package service

import (
	"example/internal/domain/model"
	domainRepo "example/internal/domain/repository"
)

type TaskService struct {
	taskRepo domainRepo.TaskRepository
}

func NewTaskService(taskRepo domainRepo.TaskRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo}
}

func (s *TaskService) Create(t *model.Task) (*model.Task, error) {
	return s.taskRepo.Create(t)
}

func (s *TaskService) FindByID(id uint64) (*model.Task, error) {
	return s.taskRepo.FindByID(id)
}

func (s *TaskService) List() ([]*model.Task, error) {
	return s.taskRepo.List()
}

func (s *TaskService) Delete(id uint64) error {
	return s.taskRepo.Delete(id)
}
