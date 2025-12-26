package model

import "time"

// Reminder はリマインダーを表す構造体です
type Reminder struct {
	ID          string    `json:"id"`                    // リマインダーの一意識別子
	TaskID      *string   `json:"task_id,omitempty"`     // 関連するタスクの一意識別子（nullable）
	Title       string    `json:"title"`                 // リマインダーのタイトル
	Description *string   `json:"description,omitempty"` // リマインダーの詳細説明
	NotifyAt    time.Time `json:"notify_at"`             // 通知時間
	Recurrence  *string   `json:"recurrence,omitempty"`  // 繰り返し（例: "daily", "weekly", "monthly"）
	CreatedAt   time.Time `json:"created_at"`            // 作成日時
	UpdatedAt   time.Time `json:"updated_at"`            // 更新日時
}
