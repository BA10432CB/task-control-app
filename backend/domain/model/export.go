package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// ExportData はエクスポートされる全データを表す構造体です
type ExportData struct {
	Version    string         `json:"version"`     // データフォーマットバージョン
	ExportedAt time.Time      `json:"exported_at"` // エクスポート日時
	Tasks      []Task         `json:"tasks"`       // タスク一覧
	Meetings   []Meeting      `json:"meetings"`    // ミーティング一覧
	Reminders  []Reminder     `json:"reminders"`   // リマインダー一覧
	Metadata   ExportMetadata `json:"metadata"`    // メタデータ
}

// ExportMetadata はエクスポートデータのメタ情報です
type ExportMetadata struct {
	TotalTasks     int    `json:"total_tasks"`
	TotalMeetings  int    `json:"total_meetings"`
	TotalReminders int    `json:"total_reminders"`
	Checksum       string `json:"checksum"` // データ整合性チェック用
}

// CalculateChecksum はエクスポートデータのチェックサムを計算します
func (e *ExportData) CalculateChecksum() (string, error) {
	// Checksumフィールドを除外してJSON化
	data := struct {
		Version    string     `json:"version"`
		ExportedAt time.Time  `json:"exported_at"`
		Tasks      []Task     `json:"tasks"`
		Meetings   []Meeting  `json:"meetings"`
		Reminders  []Reminder `json:"reminders"`
	}{
		Version:    e.Version,
		ExportedAt: e.ExportedAt,
		Tasks:      e.Tasks,
		Meetings:   e.Meetings,
		Reminders:  e.Reminders,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:]), nil
}

// ValidateChecksum はチェックサムを検証します
func (e *ExportData) ValidateChecksum() (bool, error) {
	calculated, err := e.CalculateChecksum()
	if err != nil {
		return false, err
	}
	return calculated == e.Metadata.Checksum, nil
}

// ImportMode はインポート時の動作モードを表します
type ImportMode string

const (
	ImportModeReplace ImportMode = "replace" // 既存データを全削除して置き換え
	ImportModeMerge   ImportMode = "merge"   // 新規IDのみ追加
	ImportModeUpdate  ImportMode = "update"  // 既存IDは更新、新規IDは追加
)
