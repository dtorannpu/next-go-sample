package repository_test

import (
	"example/internal/domain"
	"example/internal/domain/model"
	"example/internal/infrastructure/db/gorm/entity"
	"example/internal/infrastructure/db/gorm/repository"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&entity.Task{})
	assert.NoError(t, err)

	return db
}

func TestTaskRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewTaskRepository(db)

	task := &model.Task{
		Title:       "Test Task",
		Description: "Test Description",
	}

	result, err := repo.Create(task)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Test Task", result.Title)
	assert.Equal(t, "Test Description", result.Description)
	assert.NotZero(t, result.ID)
}

func TestTaskRepository_FindByID(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewTaskRepository(db)

	task := &model.Task{
		Title:       "Test Task",
		Description: "Test Description",
	}
	createdTask, err := repo.Create(task)
	assert.NoError(t, err)

	foundTask, err := repo.FindByID(createdTask.ID)

	assert.NoError(t, err)
	assert.NotNil(t, foundTask)
	assert.Equal(t, createdTask.ID, foundTask.ID)
	assert.Equal(t, "Test Task", foundTask.Title)
	assert.Equal(t, "Test Description", foundTask.Description)
}

func TestTaskRepository_FindByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewTaskRepository(db)

	foundTask, err := repo.FindByID(999)

	assert.Equal(t, err, domain.ErrTaskNotFound)
	assert.Nil(t, foundTask)
}

func TestTaskRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewTaskRepository(db)

	task := &model.Task{
		Title:       "Original Task",
		Description: "Original Description",
	}
	createdTask, err := repo.Create(task)
	assert.NoError(t, err)

	createdTask.Title = "Updated Task"
	createdTask.Description = "Updated Description"

	err = repo.Update(createdTask)
	assert.NoError(t, err)

	foundTask, err := repo.FindByID(createdTask.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Updated Task", foundTask.Title)
	assert.Equal(t, "Updated Description", foundTask.Description)
}

func TestTaskRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewTaskRepository(db)

	task := &model.Task{
		Title:       "Task to Delete",
		Description: "This will be deleted",
	}
	createdTask, err := repo.Create(task)
	assert.NoError(t, err)

	err = repo.Delete(createdTask.ID)
	assert.NoError(t, err)

	foundTask, err := repo.FindByID(createdTask.ID)
	assert.Error(t, err)
	assert.Nil(t, foundTask)
}
