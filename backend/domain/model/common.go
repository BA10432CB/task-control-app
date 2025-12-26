package model

// StatusType はタスクの状態を表す型です
type StatusType int

// StatusType の定義
const (
	StatusPending StatusType = iota
	StatusInProgress
	StatusCompleted
)
