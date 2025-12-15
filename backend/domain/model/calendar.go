package model

import "time"

// Calendar はカレンダーイベントを表す構造体です
type Calendar struct {
	ID           string         `json:"id"`                     // カレンダーイベントの一意識別子
	TaskID       string         `json:"task_id"`                // 関連するタスクの一意識別子
	StartTime    time.Time      `json:"start_time"`             // 開始時間
	EndTime      *time.Time     `json:"end_time,omitempty"`     // 終了時間
	Description  string         `json:"description"`            // イベントの説明
	Recurrence   *string        `json:"recurrence,omitempty"`   // 繰り返し（例: "daily", "weekly", "monthly"）
	Notification *time.Duration `json:"notification,omitempty"` // 通知時間（例: 5分前など）
}
