package repository

import "github.com/tanakatoshimitsu/task-control-app/backend/domain/model"

type TaskRepository interface {
	FindAll() ([]model.Task, error)
	FindByID(id string) (*model.Task, error)
	Create(task model.Task) error
	Update(task model.Task) error
	Delete(id string) error
}
