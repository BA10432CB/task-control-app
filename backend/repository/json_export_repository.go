package repository

import (
	"fmt"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

// JSONExportRepository はエクスポート/インポート機能を提供します
type JSONExportRepository struct {
	taskRepo     domain_repo.TaskRepository
	meetingRepo  domain_repo.MeetingRepository
	reminderRepo domain_repo.ReminderRepository
}

func NewJSONExportRepository(
	taskRepo domain_repo.TaskRepository,
	meetingRepo domain_repo.MeetingRepository,
	reminderRepo domain_repo.ReminderRepository,
) *JSONExportRepository {
	return &JSONExportRepository{
		taskRepo:     taskRepo,
		meetingRepo:  meetingRepo,
		reminderRepo: reminderRepo,
	}
}

// ExportAll は全データをエクスポートします
func (r *JSONExportRepository) ExportAll() (*model.ExportData, error) {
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
func (r *JSONExportRepository) ImportAll(data *model.ExportData, mode model.ImportMode) error {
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
func (r *JSONExportRepository) importReplace(data *model.ExportData) error {
	// タスク - JSONTaskRepositoryにキャストして内部メソッドにアクセス
	jsonTaskRepo := r.taskRepo.(*JSONTaskRepository)
	jsonTaskRepo.mu.Lock()
	if err := jsonTaskRepo.saveWithoutLock(data.Tasks); err != nil {
		jsonTaskRepo.mu.Unlock()
		return fmt.Errorf("failed to save tasks: %w", err)
	}
	jsonTaskRepo.mu.Unlock()

	// ミーティング
	jsonMeetingRepo := r.meetingRepo.(*JSONMeetingRepository)
	jsonMeetingRepo.mu.Lock()
	if err := jsonMeetingRepo.saveWithoutLock(data.Meetings); err != nil {
		jsonMeetingRepo.mu.Unlock()
		return fmt.Errorf("failed to save meetings: %w", err)
	}
	jsonMeetingRepo.mu.Unlock()

	// リマインダー
	jsonReminderRepo := r.reminderRepo.(*JSONReminderRepository)
	jsonReminderRepo.mu.Lock()
	if err := jsonReminderRepo.saveWithoutLock(data.Reminders); err != nil {
		jsonReminderRepo.mu.Unlock()
		return fmt.Errorf("failed to save reminders: %w", err)
	}
	jsonReminderRepo.mu.Unlock()

	return nil
}

// importMerge は新規IDのみ追加します
func (r *JSONExportRepository) importMerge(data *model.ExportData) error {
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
func (r *JSONExportRepository) importUpdate(data *model.ExportData) error {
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
