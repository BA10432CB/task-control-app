package model

import "time"

// Meeting は会議/カレンダーイベントを表す構造体です
type Meeting struct {
	ID           string         `json:"id"`                     // 会議の一意識別子
	TaskID       *string        `json:"task_id,omitempty"`      // 関連するタスクの一意識別子（nullable）
	Title        string         `json:"title"`                  // 会議のタイトル
	StartTime    time.Time      `json:"start_time"`             // 開始時間
	EndTime      *time.Time     `json:"end_time,omitempty"`     // 終了時間
	Location     *string        `json:"location,omitempty"`     // 会議の場所またはURL
	Description  *string        `json:"description,omitempty"`  // イベントの説明
	Recurrence   *string        `json:"recurrence,omitempty"`   // 繰り返し（例: "daily", "weekly", "monthly"）
	Notification *time.Duration `json:"notification,omitempty"` // 通知時間（例: 5分前など）
	Attended     bool           `json:"attended"`               // 参加済みフラグ
	CreatedAt    time.Time      `json:"created_at"`             // 作成日時
	UpdatedAt    time.Time      `json:"updated_at"`             // 更新日時
}
