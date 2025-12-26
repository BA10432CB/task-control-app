package repository

import "github.com/tanakatoshimitsu/task-control-app/backend/domain/model"

// MeetingRepository はミーティングのリポジトリインターフェースです
type MeetingRepository interface {
	// FindAll は全てのミーティングを取得します
	FindAll() ([]model.Meeting, error)

	// FindByID は指定されたIDのミーティングを取得します
	FindByID(id string) (*model.Meeting, error)

	// FindByTaskID は指定されたタスクIDに紐づくミーティング一覧を取得します
	FindByTaskID(taskID string) ([]model.Meeting, error)

	// Create は新しいミーティングを作成します
	Create(meeting model.Meeting) error

	// Update は既存のミーティングを更新します
	Update(meeting model.Meeting) error

	// Delete は指定されたIDのミーティングを削除します
	Delete(id string) error
}
