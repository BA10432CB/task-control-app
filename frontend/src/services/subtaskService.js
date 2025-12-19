import api from './api'

  // サブタスク関連のAPI呼び出しを管理
export const subtaskService = {
    //特定タスクのサブタスク一覧を取得
    async getSubtasks(taskId) {
        const response = await api.get(`/tasks/${taskId}/subtasks`)
        return response.data
    },

    // 特定のサブタスクを取得
    async getSubtask(id) {
        const response = await api.get(`/subtasks/${id}`)
        return response.data
    },

    /**
     * サブタスクを作成
     * @param {string} taskId - 親タスクのID
     * @param {Object} data - { title, description, due_date }
     */
    async createSubtask(taskId, data) {
        const response = await api.post(`/tasks/${taskId}/subtasks`, data)
        return response.data
    },

    /**
     * サブタスクを更新
     * @param {string} id - サブタスクID
     * @param {Object} data - { title, description, status, due_date }
     */
    async updateSubtask(id, data) {
        const response = await api.put(`/subtasks/${id}`, data)
        return response.data
    },

    // サブタスクを削除
    async deleteSubtask(id) {
        const response = await api.delete(`/subtasks/${id}`)
        return response.data
    },
  }