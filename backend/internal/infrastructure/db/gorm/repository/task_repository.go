package repository

import (
	"example/internal/domain/model"
	domainRepo "example/internal/domain/repository"
	"example/internal/infrastructure/db/gorm/entity"

	"gorm.io/gorm"
)

type taskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) domainRepo.TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(t *model.Task) (*model.Task, error) {
	e := entity.Task{
		Title:       t.Title,
		Description: t.Description,
	}
	if err := r.db.Create(&e).Error; err != nil {
		return nil, err
	}
	t.ID = e.ID
	return t, nil
}

func (r *taskRepository) FindByID(id uint) (*model.Task, error) {
	var e entity.Task
	if err := r.db.First(&e, id).Error; err != nil {
		return nil, err
	}
	return &model.Task{ID: e.ID, Title: e.Title, Description: e.Description}, nil
}

func (r *taskRepository) Update(t *model.Task) error {
	e := entity.Task{Model: gorm.Model{ID: t.ID}, Title: t.Title, Description: t.Description}
	return r.db.Save(&e).Error
}

func (r *taskRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Task{}, id).Error
}
