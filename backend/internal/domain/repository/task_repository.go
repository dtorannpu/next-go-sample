package repository

import "example/internal/domain/model"

type TaskRepository interface {
	Create(*model.Task) (*model.Task, error)
	FindByID(id uint64) (*model.Task, error)
	Update(task *model.Task) error
	Delete(id uint64) error
	List() ([]*model.Task, error)
}
