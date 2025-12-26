package repository

import "github.com/tanakatoshimitsu/task-control-app/backend/domain/model"

// TaskRepository はタスクのリポジトリインターフェースです
type TaskRepository interface {
	// FindAll は全てのタスクを取得します
	FindAll() ([]model.Task, error)

	// FindByID は指定されたIDのタスクを取得します
	FindByID(id string) (*model.Task, error)

	// Create は新しいタスクを作成します
	Create(task model.Task) error

	// Update は既存のタスクを更新します
	Update(task model.Task) error

	// Delete は指定されたIDのタスクを削除します
	Delete(id string) error
}
