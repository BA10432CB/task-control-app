package usecase

import (
	"errors"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	"github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

type SubtaskUsecase struct {
	subtaskRepo repository.SubtaskRepository
	taskRepo    repository.TaskRepository // 親タスクの存在確認用
}

func NewSubtaskUsecase(
	subtaskRepo repository.SubtaskRepository,
	taskRepo repository.TaskRepository,
) *SubtaskUsecase {
	return &SubtaskUsecase{
		subtaskRepo: subtaskRepo,
		taskRepo:    taskRepo,
	}
}

// CreateSubtask - サブタスク新規作成
func (u *SubtaskUsecase) CreateSubtask(
	taskID, title, description string,
	dueDate *string,
) (*model.Subtask, error) {
	// 親タスクの存在確認
	_, err := u.taskRepo.FindByID(taskID)
	if err != nil {
		return nil, errors.New("parent task not found")
	}

	// バリデーション
	if title == "" {
		return nil, errors.New("title is required")
	}

	// サブタスク生成
	subtask := model.Subtask{
		ID:          GenerateID(),
		TaskID:      taskID,
		Title:       title,
		Description: description,
		Status:      model.StatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// DueDate解析
	if dueDate != nil {
		parsed, err := time.Parse(time.RFC3339, *dueDate)
		if err != nil {
			return nil, err
		}
		subtask.DueDate = &parsed
	}

	if err := u.subtaskRepo.Create(subtask); err != nil {
		return nil, err
	}

	return &subtask, nil
}

// UpdateSubtask - サブタスク更新
func (u *SubtaskUsecase) UpdateSubtask(
	id, title, description string,
	status int,
	dueDate *string,
) (*model.Subtask, error) {
	// 既存サブタスク取得
	existing, err := u.subtaskRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("subtask not found")
	}

	// バリデーション
	if title == "" {
		return nil, errors.New("title is required")
	}

	// DueDate解析
	var parsedDueDate *time.Time
	if dueDate != nil {
		parsed, err := time.Parse(time.RFC3339, *dueDate)
		if err != nil {
			return nil, err
		}
		parsedDueDate = &parsed
	}

	// 更新
	now := time.Now()
	existing.Title = title
	existing.Description = description
	existing.Status = model.StatusType(status)
	existing.DueDate = parsedDueDate
	existing.UpdatedAt = now

	// 完了時にCompletedAtを設定
	if model.StatusType(status) == model.StatusCompleted && existing.CompletedAt == nil {
		existing.CompletedAt = &now
	}
	// 未完了に戻す場合はCompletedAtをクリア
	if model.StatusType(status) != model.StatusCompleted {
		existing.CompletedAt = nil
	}

	// Repository呼び出し
	if err := u.subtaskRepo.Update(*existing); err != nil {
		return nil, err
	}

	return existing, nil
}

// GetSubtasksByTaskID - 特定タスクのサブタスク一覧取得
func (u *SubtaskUsecase) GetSubtasksByTaskID(taskID string) ([]model.Subtask, error) {
	return u.subtaskRepo.FindByTaskID(taskID)
}

// GetSubtask - サブタスク取得
func (u *SubtaskUsecase) GetSubtask(id string) (*model.Subtask, error) {
	return u.subtaskRepo.FindByID(id)
}

// DeleteSubtask - サブタスク削除
func (u *SubtaskUsecase) DeleteSubtask(id string) error {
	// 存在確認
	existing, err := u.subtaskRepo.FindByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return errors.New("subtask not found")
	}

	return u.subtaskRepo.Delete(id)
}
