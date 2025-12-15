package usecase

import (
	"errors"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	"github.com/tanakatoshimitsu/task-control-app/backend/repository"
)

type TaskUsecase struct {
	repo repository.TaskRepository
}

func NewTaskUsecase(repo *repository.TaskRepository) *TaskUsecase {
	return &TaskUsecase{repo: *repo}
}

func (u *TaskUsecase) CreateTask(title, description, priority string) (*model.Task, error) {
	// バリデーション
	if title == "" {
		return nil, errors.New("title is required")
	}

	// タスク生成
	task := model.Task{
		ID:          "",
		Title:       title,
		Description: description,
		Status:      1,
		Priority:    1,
		CreatedAt:   time.Now(),
	}

	// 保存
	err := u.repo.Save(task)
	return &task, err
}

func (u *TaskUsecase) GetAllTasks() ([]model.Task, error) {
	return u.repo.FindAll()
}
