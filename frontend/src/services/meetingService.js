import api from './api'

// 会議関連のAPI呼び出しを管理
export const meetingService = {
    // 会議一覧を取得
    async getMeetings(taskId = null) {
        const url = taskId ? `/meetings?task_id=${taskId}` : '/meetings'
        const response = await api.get(url)
        return response.data
    },

    // 特定の会議を取得
    async getMeeting(id) {
        const response = await api.get(`/meetings/${id}`)
        return response.data
    },

    /**
     * 会議を作成
     * @param {Object} data - { title, start_time, end_time, location, description, recurrence, task_id }
     */
    async createMeeting(data) {
        const response = await api.post('/meetings', data)
        return response.data
    },

    /**
     * 会議を更新
     * @param {Object} data - { id, title, start_time, end_time, location, description, recurrence, task_id }
     */
    async updateMeeting(data) {
        const response = await api.put(`/meetings/${data.id}`, data)
        return response.data
    },

    // 会議を削除
    async deleteMeeting(id) {
        const response = await api.delete(`/meetings/${id}`)
        return response.data
    },

    // 会議を参加済みとしてマーク
    async markAsAttended(id) {
        const response = await api.patch(`/meetings/${id}/attended`)
        return response.data
    },
}
