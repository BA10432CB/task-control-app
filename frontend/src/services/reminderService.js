import api from './api'

// リマインダー関連のAPI呼び出しを管理
export const reminderService = {
    // リマインダー一覧を取得
    async getReminders(taskId = null) {
        const url = taskId ? `/reminders?task_id=${taskId}` : '/reminders'
        const response = await api.get(url)
        return response.data
    },

    // 特定のリマインダーを取得
    async getReminder(id) {
        const response = await api.get(`/reminders/${id}`)
        return response.data
    },

    /**
     * リマインダーを作成
     * @param {Object} data - { title, notify_at, description, recurrence, task_id }
     */
    async createReminder(data) {
        const response = await api.post('/reminders', data)
        return response.data
    },

    /**
     * リマインダーを更新
     * @param {Object} data - { id, title, notify_at, description, recurrence, task_id }
     */
    async updateReminder(data) {
        const response = await api.put(`/reminders/${data.id}`, data)
        return response.data
    },

    // リマインダーを削除
    async deleteReminder(id) {
        const response = await api.delete(`/reminders/${id}`)
        return response.data
    },
}
