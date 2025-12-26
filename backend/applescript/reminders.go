package applescript

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
)

// RemindersHelper はReminders.appとのやり取りを行うヘルパーです
type RemindersHelper struct {
	executor *Executor
}

// NewRemindersHelper は新しいRemindersHelperを作成します
func NewRemindersHelper() *RemindersHelper {
	return &RemindersHelper{
		executor: NewExecutor(),
	}
}

// CreateReminder はReminders.appに新しいリマインダーを作成します
func (r *RemindersHelper) CreateReminder(reminder model.Reminder) error {
	// リマインダー情報をJSON形式で埋め込む
	reminderData, err := json.Marshal(reminder)
	if err != nil {
		return fmt.Errorf("failed to marshal reminder: %w", err)
	}

	// ボディにJSONデータを埋め込む
	body := fmt.Sprintf("REMINDER_DATA_START\n%s\nREMINDER_DATA_END", string(reminderData))

	// AppleScriptで日付を作成（各コンポーネントを個別に設定）
	script := fmt.Sprintf(`
		tell application "Reminders"
			tell list "Tasks"
				-- 通知時刻の設定
				set notifyYear to %d
				set notifyMonth to %d
				set notifyDay to %d
				set notifyHour to %d
				set notifyMinute to %d
				set notifySecond to %d

				-- 日付オブジェクトを作成
				set dueDate to current date
				set year of dueDate to notifyYear
				set month of dueDate to notifyMonth
				set day of dueDate to notifyDay
				set hours of dueDate to notifyHour
				set minutes of dueDate to notifyMinute
				set seconds of dueDate to notifySecond

				-- リマインダーを作成
				make new reminder with properties {name:%s, body:%s, due date:dueDate}
			end tell
		end tell
	`,
		reminder.NotifyAt.Year(), int(reminder.NotifyAt.Month()), reminder.NotifyAt.Day(),
		reminder.NotifyAt.Hour(), reminder.NotifyAt.Minute(), reminder.NotifyAt.Second(),
		r.executor.QuoteString(reminder.Title), r.executor.QuoteString(body))

	_, err = r.executor.Execute(script)
	return err
}

// GetAllReminders はReminders.appから全てのリマインダーを取得します
func (r *RemindersHelper) GetAllReminders() ([]model.Reminder, error) {
	script := `
		tell application "Reminders"
			tell list "Tasks"
				set reminderList to every reminder
				set output to ""
				repeat with aReminder in reminderList
					set output to output & "REMINDER_START\n"
					set output to output & body of aReminder & "\n"
					set output to output & "REMINDER_END\n"
				end repeat
				return output
			end tell
		end tell
	`
	
	output, err := r.executor.Execute(script)
	if err != nil {
		return nil, err
	}
	
	return r.parseRemindersFromOutput(output)
}

// GetReminderByID はReminders.appから指定されたIDのリマインダーを取得します
func (r *RemindersHelper) GetReminderByID(id string) (*model.Reminder, error) {
	reminders, err := r.GetAllReminders()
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

// GetRemindersByTaskID はReminders.appから指定されたタスクIDに紐づくリマインダーを取得します
func (r *RemindersHelper) GetRemindersByTaskID(taskID string) ([]model.Reminder, error) {
	allReminders, err := r.GetAllReminders()
	if err != nil {
		return nil, err
	}
	
	var reminders []model.Reminder
	for _, reminder := range allReminders {
		if reminder.TaskID != nil && *reminder.TaskID == taskID {
			reminders = append(reminders, reminder)
		}
	}
	
	return reminders, nil
}

// UpdateReminder はReminders.appのリマインダーを更新します
func (r *RemindersHelper) UpdateReminder(reminder model.Reminder) error {
	// 既存のリマインダーを削除して新しいリマインダーを作成する方式
	if err := r.DeleteReminder(reminder.ID); err != nil {
		// 削除失敗しても続行（リマインダーが存在しない可能性）
	}
	
	return r.CreateReminder(reminder)
}

// DeleteReminder はReminders.appからリマインダーを削除します
func (r *RemindersHelper) DeleteReminder(id string) error {
	script := fmt.Sprintf(`
		tell application "Reminders"
			tell list "Tasks"
				set reminderList to every reminder
				repeat with aReminder in reminderList
					set reminderBody to body of aReminder
					if reminderBody contains %s then
						delete aReminder
						return "deleted"
					end if
				end repeat
				return "not found"
			end tell
		end tell
	`, r.executor.QuoteString(id))
	
	output, err := r.executor.Execute(script)
	if err != nil {
		return err
	}
	
	if strings.TrimSpace(output) == "not found" {
		return fmt.Errorf("reminder not found: %s", id)
	}
	
	return nil
}

// parseRemindersFromOutput はReminders.appの出力からリマインダーを抽出します
func (r *RemindersHelper) parseRemindersFromOutput(output string) ([]model.Reminder, error) {
	var reminders []model.Reminder
	
	// REMINDER_START と REMINDER_END で区切られた各リマインダーを処理
	reminderSections := strings.Split(output, "REMINDER_START")
	for _, section := range reminderSections {
		if !strings.Contains(section, "REMINDER_END") {
			continue
		}
		
		// REMINDER_ENDより前の部分を取得
		reminderBody := strings.Split(section, "REMINDER_END")[0]
		reminderBody = strings.TrimSpace(reminderBody)
		
		// REMINDER_DATA_START と REMINDER_DATA_END の間のJSONデータを抽出
		if !strings.Contains(reminderBody, "REMINDER_DATA_START") || !strings.Contains(reminderBody, "REMINDER_DATA_END") {
			continue
		}
		
		startIdx := strings.Index(reminderBody, "REMINDER_DATA_START") + len("REMINDER_DATA_START")
		endIdx := strings.Index(reminderBody, "REMINDER_DATA_END")
		
		if startIdx >= endIdx {
			continue
		}
		
		jsonData := strings.TrimSpace(reminderBody[startIdx:endIdx])
		
		var reminder model.Reminder
		if err := json.Unmarshal([]byte(jsonData), &reminder); err != nil {
			// パースエラーはスキップ
			continue
		}
		
		reminders = append(reminders, reminder)
	}
	
	return reminders, nil
}

// EnsureTasksList はReminders.appにTasksリストが存在することを確認します
func (r *RemindersHelper) EnsureTasksList() error {
	script := `
		tell application "Reminders"
			try
				list "Tasks"
			on error
				make new list with properties {name:"Tasks"}
			end try
		end tell
	`
	
	_, err := r.executor.Execute(script)
	return err
}

// formatDateForAppleScript は時刻をAppleScript用にフォーマットします
func (r *RemindersHelper) formatDateForAppleScript(t time.Time) string {
	// AppleScriptの日付形式: "Tuesday, January 1, 2024 at 12:00:00 PM"
	return t.Format("Monday, January 2, 2006 at 3:04:05 PM")
}
