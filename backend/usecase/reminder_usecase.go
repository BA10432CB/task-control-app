package usecase

import (
	"errors"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

type ReminderUsecase struct {
	repo domain_repo.ReminderRepository
}

func NewReminderUsecase(repo domain_repo.ReminderRepository) *ReminderUsecase {
	return &ReminderUsecase{repo: repo}
}

// CreateReminder - リマインダー新規作成
func (u *ReminderUsecase) CreateReminder(
	title string,
	notifyAt string,
	description *string,
	recurrence *string,
	taskID *string,
) (*model.Reminder, error) {
	// バリデーション
	if title == "" {
		return nil, errors.New("title is required")
	}

	// NotifyAtのパース
	parsedNotifyAt, err := time.Parse(time.RFC3339, notifyAt)
	if err != nil {
		return nil, errors.New("invalid notify_at format")
	}

	// リマインダー生成
	reminder := model.Reminder{
		ID:          GenerateID(),
		TaskID:      taskID,
		Title:       title,
		Description: description,
		NotifyAt:    parsedNotifyAt,
		Recurrence:  recurrence,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Repository呼び出し
	if err := u.repo.Create(reminder); err != nil {
		return nil, err
	}

	return &reminder, nil
}

// UpdateReminder - リマインダー更新
func (u *ReminderUsecase) UpdateReminder(
	id string,
	title string,
	notifyAt string,
	description *string,
	recurrence *string,
	taskID *string,
) (*model.Reminder, error) {
	// 既存のリマインダーを取得
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// NotifyAtのパース
	parsedNotifyAt, err := time.Parse(time.RFC3339, notifyAt)
	if err != nil {
		return nil, errors.New("invalid notify_at format")
	}

	// 更新
	updated := model.Reminder{
		ID:          existing.ID,
		TaskID:      taskID,
		Title:       title,
		Description: description,
		NotifyAt:    parsedNotifyAt,
		Recurrence:  recurrence,
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   time.Now(),
	}

	if err := u.repo.Update(updated); err != nil {
		return nil, err
	}

	return &updated, nil
}

// DeleteReminder - リマインダー削除
func (u *ReminderUsecase) DeleteReminder(id string) error {
	return u.repo.Delete(id)
}

// GetReminder - リマインダー取得
func (u *ReminderUsecase) GetReminder(id string) (*model.Reminder, error) {
	return u.repo.FindByID(id)
}

// ListReminders - 全リマインダー取得
func (u *ReminderUsecase) ListReminders() ([]model.Reminder, error) {
	return u.repo.FindAll()
}

// ListRemindersByTaskID - タスクIDでリマインダー取得
func (u *ReminderUsecase) ListRemindersByTaskID(taskID string) ([]model.Reminder, error) {
	return u.repo.FindByTaskID(taskID)
}
