package model

import (
	"time"
)

// Task はタスクを表す構造体です
type Task struct {
	ID          string       `json:"id"`                     // 親タスクの一意識別子
	Title       string       `json:"title"`                  // タスクのタイトル
	Description string       `json:"description"`            // タスクの詳細説明
	Status      StatusType   `json:"status"`                 // タスクの状態（例: "pending", "in_progress", "completed"）
	Priority    PriorityType `json:"priority"`               // タスクの優先度（例: 高/中/低の範囲で設定）
	DueDate     *time.Time   `json:"due_date,omitempty"`     // 期限
	Subtasks    []Subtask    `json:"subtasks,omitempty"`     // サブタスクのリスト
	Meetings    []Meeting    `json:"meetings,omitempty"`     // 会議のリスト
	Reminders   []Reminder   `json:"reminders,omitempty"`    // リマインダーのリスト
	CreatedAt   time.Time    `json:"created_at"`             // 作成日時
	UpdatedAt   time.Time    `json:"updated_at"`             // 更新日時
	CompletedAt *time.Time   `json:"completed_at,omitempty"` // 完了日時
}

// PriorityType はタスクの優先度を表す型です
type PriorityType int

// PriorityType の定義
const (
	PriorityLow PriorityType = iota
	PriorityMedium
	PriorityHigh
)
