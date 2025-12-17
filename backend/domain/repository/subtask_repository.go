package repository

import "github.com/tanakatoshimitsu/task-control-app/backend/domain/model"

type SubtaskRepository interface {
	Create(subtask model.Subtask) error
	Update(subtask model.Subtask) error
	FindByID(id string) (*model.Subtask, error)
	FindByTaskID(taskID string) ([]model.Subtask, error) // 親タスクIDで検索
	Delete(id string) error
}
