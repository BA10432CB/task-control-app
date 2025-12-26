package applescript

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
)

// NotesHelper はNotes.appとのやり取りを行うヘルパーです
type NotesHelper struct {
	executor *Executor
}

// NewNotesHelper は新しいNotesHelperを作成します
func NewNotesHelper() *NotesHelper {
	return &NotesHelper{
		executor: NewExecutor(),
	}
}

// CreateTask はNotes.appに新しいタスクを作成します
func (n *NotesHelper) CreateTask(task model.Task) error {
	// タスク情報をJSON形式で埋め込む
	taskData, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	// Notes.appに保存するボディを作成
	body := fmt.Sprintf("TASK_DATA_START\n%s\nTASK_DATA_END", string(taskData))
	
	script := fmt.Sprintf(`
		tell application "Notes"
			tell account "iCloud"
				tell folder "Tasks"
					make new note with properties {name:%s, body:%s}
				end tell
			end tell
		end tell
	`, n.executor.QuoteString(task.Title), n.executor.QuoteString(body))
	
	_, err = n.executor.Execute(script)
	return err
}

// GetAllTasks はNotes.appから全てのタスクを取得します
func (n *NotesHelper) GetAllTasks() ([]model.Task, error) {
	script := `
		tell application "Notes"
			tell account "iCloud"
				tell folder "Tasks"
					set noteList to every note
					set output to ""
					repeat with aNote in noteList
						set output to output & "NOTE_START\n"
						set output to output & body of aNote & "\n"
						set output to output & "NOTE_END\n"
					end repeat
					return output
				end tell
			end tell
		end tell
	`
	
	output, err := n.executor.Execute(script)
	if err != nil {
		return nil, err
	}
	
	return n.parseTasksFromNotes(output)
}

// GetTaskByID はNotes.appから指定されたIDのタスクを取得します
func (n *NotesHelper) GetTaskByID(id string) (*model.Task, error) {
	tasks, err := n.GetAllTasks()
	if err != nil {
		return nil, err
	}
	
	for _, task := range tasks {
		if task.ID == id {
			return &task, nil
		}
	}
	
	return nil, fmt.Errorf("task not found: %s", id)
}

// UpdateTask はNotes.appのタスクを更新します
func (n *NotesHelper) UpdateTask(task model.Task) error {
	// 既存のノートを削除して新しいノートを作成する方式
	if err := n.DeleteTask(task.ID); err != nil {
		// 削除失敗しても続行（ノートが存在しない可能性）
	}
	
	return n.CreateTask(task)
}

// DeleteTask はNotes.appからタスクを削除します
func (n *NotesHelper) DeleteTask(id string) error {
	// 全てのノートを取得してIDが一致するものを削除
	script := fmt.Sprintf(`
		tell application "Notes"
			tell account "iCloud"
				tell folder "Tasks"
					set noteList to every note
					repeat with aNote in noteList
						set noteBody to body of aNote
						if noteBody contains %s then
							delete aNote
							return "deleted"
						end if
					end repeat
					return "not found"
				end tell
			end tell
		end tell
	`, n.executor.QuoteString(id))
	
	output, err := n.executor.Execute(script)
	if err != nil {
		return err
	}
	
	if strings.TrimSpace(output) == "not found" {
		return fmt.Errorf("task not found: %s", id)
	}
	
	return nil
}

// parseTasksFromNotes はNotes.appの出力からタスクを抽出します
func (n *NotesHelper) parseTasksFromNotes(output string) ([]model.Task, error) {
	var tasks []model.Task

	// NOTE_START と NOTE_END で区切られた各ノートを処理
	notes := strings.Split(output, "NOTE_START")
	for _, noteSection := range notes {
		if !strings.Contains(noteSection, "NOTE_END") {
			continue
		}

		// NOTE_ENDより前の部分を取得
		noteBody := strings.Split(noteSection, "NOTE_END")[0]
		noteBody = strings.TrimSpace(noteBody)

		// HTMLタグを除去
		noteBody = n.stripHTMLTags(noteBody)

		// HTMLエンティティをデコード
		noteBody = html.UnescapeString(noteBody)

		// TASK_DATA_START と TASK_DATA_END の間のJSONデータを抽出
		if !strings.Contains(noteBody, "TASK_DATA_START") || !strings.Contains(noteBody, "TASK_DATA_END") {
			continue
		}

		startIdx := strings.Index(noteBody, "TASK_DATA_START") + len("TASK_DATA_START")
		endIdx := strings.Index(noteBody, "TASK_DATA_END")

		if startIdx >= endIdx {
			continue
		}

		jsonData := strings.TrimSpace(noteBody[startIdx:endIdx])

		var task model.Task
		if err := json.Unmarshal([]byte(jsonData), &task); err != nil {
			// パースエラーはスキップ（デバッグ用にログ出力）
			fmt.Printf("Failed to parse task JSON: %v\nJSON data: %s\n", err, jsonData)
			continue
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

// stripHTMLTags はHTML タグを除去します
func (n *NotesHelper) stripHTMLTags(s string) string {
	// <tag>...</tag> や <tag/> のようなタグを除去
	re := regexp.MustCompile(`<[^>]*>`)
	return re.ReplaceAllString(s, "")
}

// EnsureTasksFolder はNotes.appにTasksフォルダが存在することを確認します
func (n *NotesHelper) EnsureTasksFolder() error {
	script := `
		tell application "Notes"
			tell account "iCloud"
				try
					folder "Tasks"
				on error
					make new folder with properties {name:"Tasks"}
				end try
			end tell
		end tell
	`
	
	_, err := n.executor.Execute(script)
	return err
}

// FormatDueDate はdue_dateをAppleScript用にフォーマットします
func (n *NotesHelper) FormatDueDate(t *time.Time) string {
	if t == nil {
		return "null"
	}
	return t.Format(time.RFC3339)
}
