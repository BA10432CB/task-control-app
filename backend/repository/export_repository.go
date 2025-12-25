package repository

import (
	"fmt"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
)

// ExportRepository はエクスポート/インポート機能を提供します
type ExportRepository struct {
	taskRepo     *TaskRepository
	meetingRepo  *MeetingRepository
	reminderRepo *ReminderRepository
}

func NewExportRepository(
	taskRepo *TaskRepository,
	meetingRepo *MeetingRepository,
	reminderRepo *ReminderRepository,
) *ExportRepository {
	return &ExportRepository{
		taskRepo:     taskRepo,
		meetingRepo:  meetingRepo,
		reminderRepo: reminderRepo,
	}
}

// ExportAll は全データをエクスポートします
func (r *ExportRepository) ExportAll() (*model.ExportData, error) {
	tasks, err := r.taskRepo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tasks: %w", err)
	}

	meetings, err := r.meetingRepo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch meetings: %w", err)
	}

	reminders, err := r.reminderRepo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch reminders: %w", err)
	}

	exportData := &model.ExportData{
		Version:    "1.0",
		ExportedAt: time.Now(),
		Tasks:      tasks,
		Meetings:   meetings,
		Reminders:  reminders,
		Metadata: model.ExportMetadata{
			TotalTasks:     len(tasks),
			TotalMeetings:  len(meetings),
			TotalReminders: len(reminders),
		},
	}

	// チェックサム計算
	checksum, err := exportData.CalculateChecksum()
	if err != nil {
		return nil, fmt.Errorf("failed to calculate checksum: %w", err)
	}
	exportData.Metadata.Checksum = checksum

	return exportData, nil
}

// ImportAll はデータをインポートします
func (r *ExportRepository) ImportAll(data *model.ExportData, mode model.ImportMode) error {
	// チェックサム検証（checksumが空でない場合のみ）
	if data.Metadata.Checksum != "" {
		valid, err := data.ValidateChecksum()
		if err != nil {
			return fmt.Errorf("checksum validation error: %w", err)
		}
		if !valid {
			return fmt.Errorf("checksum mismatch: data may be corrupted")
		}
	}

	// バージョンチェック
	if data.Version != "1.0" {
		return fmt.Errorf("unsupported data version: %s", data.Version)
	}

	switch mode {
	case model.ImportModeReplace:
		return r.importReplace(data)
	case model.ImportModeMerge:
		return r.importMerge(data)
	case model.ImportModeUpdate:
		return r.importUpdate(data)
	default:
		return fmt.Errorf("unknown import mode: %s", mode)
	}
}

// importReplace は既存データを全削除して置き換えます
func (r *ExportRepository) importReplace(data *model.ExportData) error {
	// タスク
	r.taskRepo.mu.Lock()
	if err := r.taskRepo.saveWithoutLock(data.Tasks); err != nil {
		r.taskRepo.mu.Unlock()
		return fmt.Errorf("failed to save tasks: %w", err)
	}
	r.taskRepo.mu.Unlock()

	// ミーティング
	r.meetingRepo.mu.Lock()
	if err := r.meetingRepo.saveWithoutLock(data.Meetings); err != nil {
		r.meetingRepo.mu.Unlock()
		return fmt.Errorf("failed to save meetings: %w", err)
	}
	r.meetingRepo.mu.Unlock()

	// リマインダー
	r.reminderRepo.mu.Lock()
	if err := r.reminderRepo.saveWithoutLock(data.Reminders); err != nil {
		r.reminderRepo.mu.Unlock()
		return fmt.Errorf("failed to save reminders: %w", err)
	}
	r.reminderRepo.mu.Unlock()

	return nil
}

// importMerge は新規IDのみ追加します
func (r *ExportRepository) importMerge(data *model.ExportData) error {
	// タスク
	existingTasks, err := r.taskRepo.FindAll()
	if err != nil {
		return fmt.Errorf("failed to fetch existing tasks: %w", err)
	}
	existingTaskIDs := make(map[string]bool)
	for _, task := range existingTasks {
		existingTaskIDs[task.ID] = true
	}

	for _, task := range data.Tasks {
		if !existingTaskIDs[task.ID] {
			if err := r.taskRepo.Create(task); err != nil {
				return fmt.Errorf("failed to create task %s: %w", task.ID, err)
			}
		}
	}

	// ミーティング
	existingMeetings, err := r.meetingRepo.FindAll()
	if err != nil {
		return fmt.Errorf("failed to fetch existing meetings: %w", err)
	}
	existingMeetingIDs := make(map[string]bool)
	for _, meeting := range existingMeetings {
		existingMeetingIDs[meeting.ID] = true
	}

	for _, meeting := range data.Meetings {
		if !existingMeetingIDs[meeting.ID] {
			if err := r.meetingRepo.Create(meeting); err != nil {
				return fmt.Errorf("failed to create meeting %s: %w", meeting.ID, err)
			}
		}
	}

	// リマインダー
	existingReminders, err := r.reminderRepo.FindAll()
	if err != nil {
		return fmt.Errorf("failed to fetch existing reminders: %w", err)
	}
	existingReminderIDs := make(map[string]bool)
	for _, reminder := range existingReminders {
		existingReminderIDs[reminder.ID] = true
	}

	for _, reminder := range data.Reminders {
		if !existingReminderIDs[reminder.ID] {
			if err := r.reminderRepo.Create(reminder); err != nil {
				return fmt.Errorf("failed to create reminder %s: %w", reminder.ID, err)
			}
		}
	}

	return nil
}

// importUpdate は既存IDは更新、新規IDは追加します
func (r *ExportRepository) importUpdate(data *model.ExportData) error {
	// タスク
	existingTasks, err := r.taskRepo.FindAll()
	if err != nil {
		return fmt.Errorf("failed to fetch existing tasks: %w", err)
	}
	existingTaskIDs := make(map[string]bool)
	for _, task := range existingTasks {
		existingTaskIDs[task.ID] = true
	}

	for _, task := range data.Tasks {
		if existingTaskIDs[task.ID] {
			if err := r.taskRepo.Update(task); err != nil {
				return fmt.Errorf("failed to update task %s: %w", task.ID, err)
			}
		} else {
			if err := r.taskRepo.Create(task); err != nil {
				return fmt.Errorf("failed to create task %s: %w", task.ID, err)
			}
		}
	}

	// ミーティング
	existingMeetings, err := r.meetingRepo.FindAll()
	if err != nil {
		return fmt.Errorf("failed to fetch existing meetings: %w", err)
	}
	existingMeetingIDs := make(map[string]bool)
	for _, meeting := range existingMeetings {
		existingMeetingIDs[meeting.ID] = true
	}

	for _, meeting := range data.Meetings {
		if existingMeetingIDs[meeting.ID] {
			if err := r.meetingRepo.Update(meeting); err != nil {
				return fmt.Errorf("failed to update meeting %s: %w", meeting.ID, err)
			}
		} else {
			if err := r.meetingRepo.Create(meeting); err != nil {
				return fmt.Errorf("failed to create meeting %s: %w", meeting.ID, err)
			}
		}
	}

	// リマインダー
	existingReminders, err := r.reminderRepo.FindAll()
	if err != nil {
		return fmt.Errorf("failed to fetch existing reminders: %w", err)
	}
	existingReminderIDs := make(map[string]bool)
	for _, reminder := range existingReminders {
		existingReminderIDs[reminder.ID] = true
	}

	for _, reminder := range data.Reminders {
		if existingReminderIDs[reminder.ID] {
			if err := r.reminderRepo.Update(reminder); err != nil {
				return fmt.Errorf("failed to update reminder %s: %w", reminder.ID, err)
			}
		} else {
			if err := r.reminderRepo.Create(reminder); err != nil {
				return fmt.Errorf("failed to create reminder %s: %w", reminder.ID, err)
			}
		}
	}

	return nil
}
