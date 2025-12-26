import { format, formatDistanceToNow, parseISO } from 'date-fns'
import { ja } from 'date-fns/locale'

// 日付をyyyy/MM/dd形式でフォーマット
export function formatDate(date) {
    if (!date) return '-'

    try {
        const dateObj = typeof date === 'string' ? parseISO(date) : date
        return format(dateObj, 'yyyy/MM/dd', { locale: ja })
    } catch (error) {
        console.error('Date format error:', error)
        return '-'
    }
}

// 日時を "YYYY/MM/DD HH:mm" 形式でフォーマット
export function formatDateTime(date) {
    if (!date) return '-'

    try {
        const dateObj = typeof date === 'string' ? parseISO(date) : date
        return format(dateObj, 'yyyy/MM/dd HH:mm', { locale: ja })
    } catch (error) {
        console.error('DateTime format error:', error)
        return '-'
    }
}

// 相対時間を表示 (例: "2日前", "3時間後")
export function formatRelativeTime(date) {
    if (!date) return '-'

    try {
        const dateObj = typeof date === 'string' ? parseISO(date) : date
        return formatDistanceToNow(dateObj, { addSuffix: true, locale: ja })
    } catch (error) {
        console.error('Relative time format error:', error)
        return '-'
    }
}

// ISO 8601形式の文字列に変換（バックエンドに送信用）
export function toISOString(date) {
    if (!date) return null

    try {
        const dateObj = typeof date === 'string' ? parseISO(date) : date
        return dateObj.toISOString()
    } catch (error) {
        console.error('ISO string conversion error:', error)
        return null
    }
}

