package repository

import "github.com/tanakatoshimitsu/task-control-app/backend/domain/model"

// ReminderRepository はリマインダーのリポジトリインターフェースです
type ReminderRepository interface {
	// FindAll は全てのリマインダーを取得します
	FindAll() ([]model.Reminder, error)

	// FindByID は指定されたIDのリマインダーを取得します
	FindByID(id string) (*model.Reminder, error)

	// FindByTaskID は指定されたタスクIDに紐づくリマインダー一覧を取得します
	FindByTaskID(taskID string) ([]model.Reminder, error)

	// Create は新しいリマインダーを作成します
	Create(reminder model.Reminder) error

	// Update は既存のリマインダーを更新します
	Update(reminder model.Reminder) error

	// Delete は指定されたIDのリマインダーを削除します
	Delete(id string) error
}
