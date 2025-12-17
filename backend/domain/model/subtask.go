package model

import "time"

// Subtask はサブタスクを表す構造体です
type Subtask struct {
	ID          string     `json:"id"`                     // サブタスクの一意識別子
	TaskID      string     `json:"task_id"`                // 親タスクの一意識別子
	Title       string     `json:"title"`                  // サブタスクのタイトル
	Description string     `json:"description"`            // サブタスクの詳細説明
	Status      StatusType `json:"status"`                 // サブタスクの状態（例: "pending", "in_progress", "completed"）
	DueDate     *time.Time `json:"due_date,omitempty"`     // 期限
	CreatedAt   time.Time  `json:"created_at"`             // 作成日時
	UpdatedAt   time.Time  `json:"updated_at"`             // 更新日時
	CompletedAt *time.Time `json:"completed_at,omitempty"` // 完了日時
}
