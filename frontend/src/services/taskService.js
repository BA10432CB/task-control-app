import api from './api'

// タスク関連のAPI呼び出しを管理
export const taskService = {
    // タスク一覧を取得
    async getTasks() {
        const response = await api.get('/tasks')
        return response.data
    },

    // 特定のタスクを取得
    async getTask(id) {
        const response = await api.get(`/tasks/${id}`)
        return response.data
    },

    /**
     * タスクを作成
     * @param {Object} data - { title, description, priority, due_date }
     */
    async createTask(data) {
        const response = await api.post('/tasks', data)
        return response.data
    },

    /**
     * タスクを更新
     * @param {Object} data - { id, title, description, priority, status, due_date }
     */
    async updateTask(data) {
        const response = await api.put('/tasks', data)
        return response.data
    },

    // タスクを削除
    async deleteTask(id) {
        const response = await api.delete(`/tasks/${id}`)
        return response.data
    },
}