package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

// JSONReminderRepository はJSONファイルベースのReminderRepositoryの実装です
type JSONReminderRepository struct {
	filePath string
	mu       sync.RWMutex // 並行アクセスを防ぐためのmutex
}

// interface実装の確認
var _ domain_repo.ReminderRepository = (*JSONReminderRepository)(nil)

func NewJSONReminderRepository(filePath string) *JSONReminderRepository {
	return &JSONReminderRepository{
		filePath: filePath,
		mu:       sync.RWMutex{},
	}
}

// FindAll - 全件取得
func (r *JSONReminderRepository) FindAll() ([]model.Reminder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.findAllWithoutLock()
}

// FindByID - ID指定で取得
func (r *JSONReminderRepository) FindByID(id string) (*model.Reminder, error) {
	reminders, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	for _, reminder := range reminders {
		if reminder.ID == id {
			return &reminder, nil
		}
	}

	return nil, fmt.Errorf("reminder not found: %s", id)
}

// FindByTaskID - タスクIDでリマインダーを取得
func (r *JSONReminderRepository) FindByTaskID(taskID string) ([]model.Reminder, error) {
	reminders, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	var result []model.Reminder
	for _, reminder := range reminders {
		if reminder.TaskID != nil && *reminder.TaskID == taskID {
			result = append(result, reminder)
		}
	}

	return result, nil
}

// ロックなしで読み込み（内部用）
func (r *JSONReminderRepository) findAllWithoutLock() ([]model.Reminder, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Reminder{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return []model.Reminder{}, nil
	}

	var reminders []model.Reminder
	if err := json.Unmarshal(data, &reminders); err != nil {
		return nil, err
	}

	return reminders, nil
}

// saveWithoutLock - ロックなしで保存
func (r *JSONReminderRepository) saveWithoutLock(reminders []model.Reminder) error {
	data, err := json.MarshalIndent(reminders, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}

// Create - リマインダーを作成
func (r *JSONReminderRepository) Create(reminder model.Reminder) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	reminders, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	// 重複チェック
	for _, rem := range reminders {
		if rem.ID == reminder.ID {
			return fmt.Errorf("reminder already exists: %s", reminder.ID)
		}
	}

	reminders = append(reminders, reminder)
	return r.saveWithoutLock(reminders)
}

// Update - リマインダーを更新
func (r *JSONReminderRepository) Update(reminder model.Reminder) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	reminders, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	// 存在チェック & 更新
	found := false
	for i, rem := range reminders {
		if rem.ID == reminder.ID {
			reminders[i] = reminder
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("reminder not found: %s", reminder.ID)
	}

	return r.saveWithoutLock(reminders)
}

// Delete - リマインダーを削除
func (r *JSONReminderRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	reminders, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	newReminders := []model.Reminder{}
	found := false
	for _, reminder := range reminders {
		if reminder.ID != id {
			newReminders = append(newReminders, reminder)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("reminder not found: %s", id)
	}

	return r.saveWithoutLock(newReminders)
}
