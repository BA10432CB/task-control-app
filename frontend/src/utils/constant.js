// ステータス定数（バックエンドと同じ値）
export const STATUS = {
PENDING: 0,
IN_PROGRESS: 1,
COMPLETED: 2
}

// 優先度定数（バックエンドと同じ値）
export const PRIORITY = {
LOW: 0,
MEDIUM: 1,
HIGH: 2
}

// ステータスラベル
export const STATUS_LABELS = {
[STATUS.PENDING]: '未着手',
[STATUS.IN_PROGRESS]: '進行中',
[STATUS.COMPLETED]: '完了'
}

// 優先度ラベル
export const PRIORITY_LABELS = {
[PRIORITY.LOW]: '低',
[PRIORITY.MEDIUM]: '中',
[PRIORITY.HIGH]: '高'
}

// 優先度カラー（Vuetifyのカラー名）
export const PRIORITY_COLORS = {
[PRIORITY.LOW]: 'grey',
[PRIORITY.MEDIUM]: 'orange',
[PRIORITY.HIGH]: 'red'
}

// ステータスカラー
export const STATUS_COLORS = {
[STATUS.PENDING]: 'grey',
[STATUS.IN_PROGRESS]: 'blue',
[STATUS.COMPLETED]: 'success'
}