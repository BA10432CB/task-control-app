package repository

import (
	"github.com/tanakatoshimitsu/task-control-app/backend/applescript"
	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

// AppleScriptReminderRepository はAppleScript経由でReminders.appを使用するReminderRepositoryの実装です
type AppleScriptReminderRepository struct {
	remindersHelper *applescript.RemindersHelper
}

// interface実装の確認
var _ domain_repo.ReminderRepository = (*AppleScriptReminderRepository)(nil)

// NewAppleScriptReminderRepository は新しいAppleScriptReminderRepositoryを作成します
func NewAppleScriptReminderRepository() (*AppleScriptReminderRepository, error) {
	helper := applescript.NewRemindersHelper()
	
	// Tasksリストの存在を確認
	if err := helper.EnsureTasksList(); err != nil {
		return nil, err
	}
	
	return &AppleScriptReminderRepository{
		remindersHelper: helper,
	}, nil
}

// FindAll は全てのリマインダーを取得します
func (r *AppleScriptReminderRepository) FindAll() ([]model.Reminder, error) {
	return r.remindersHelper.GetAllReminders()
}

// FindByID は指定されたIDのリマインダーを取得します
func (r *AppleScriptReminderRepository) FindByID(id string) (*model.Reminder, error) {
	return r.remindersHelper.GetReminderByID(id)
}

// FindByTaskID は指定されたタスクIDに紐づくリマインダー一覧を取得します
func (r *AppleScriptReminderRepository) FindByTaskID(taskID string) ([]model.Reminder, error) {
	return r.remindersHelper.GetRemindersByTaskID(taskID)
}

// Create は新しいリマインダーを作成します
func (r *AppleScriptReminderRepository) Create(reminder model.Reminder) error {
	return r.remindersHelper.CreateReminder(reminder)
}

// Update は既存のリマインダーを更新します
func (r *AppleScriptReminderRepository) Update(reminder model.Reminder) error {
	return r.remindersHelper.UpdateReminder(reminder)
}

// Delete は指定されたIDのリマインダーを削除します
func (r *AppleScriptReminderRepository) Delete(id string) error {
	return r.remindersHelper.DeleteReminder(id)
}
