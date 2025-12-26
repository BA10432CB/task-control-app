import { defineStore } from 'pinia'
import { taskService } from '@/services/taskService'
import { subtaskService } from '@/services/subtaskService'

export const useTaskStore = defineStore('task', {
    state: () => ({
        tasks: [],          // タスク一覧
        loading: false,     // ローディング状態
        error: null,        // エラー情報
        activeTaskId: null, // アコーディオンで展開中のタスクID
    }),

    getters: {
        // アクティブなタスクを取得
        activeTasks: (state) => {
            return state.tasks.filter(task => task.status != 2)
        },

        completedTasks: (state) => {
            return state.tasks.filter(task => task.status == 2)
        },

        getTaskById: (state) => {
            return (id) => state.tasks.find(task => task.id === id)
        },
    },

    actions: {
        // タスク一覧を取得
        async fetchTasks() {
            this.loading = true
            this.error = null
            try {
                const data = await taskService.getTasks()
                this.tasks = data.tasks || []
            } catch (error) {
                this.error = error
            } finally {
                this.loading = false
            }
        },

        // タスクを作成
        async createTask(taskData) {
            this.loading = true
            this.error = null
            try {
                const newTask = await taskService.createTask(taskData)
                this.tasks.push(newTask)
                return newTask
            } catch (error) {
                this.error = error.message
                console.error('Failed to create task:', error)
                throw error
            } finally {
                this.loading = false
            }
        },

        // タスクを更新
        async updateTask(taskData) {
            this.loading = true
            this.error = null
            try {
                const updatedTask = await taskService.updateTask(taskData)
                const index = this.tasks.findIndex(t => t.id === updatedTask.id)
                if (index !== -1) {
                    this.tasks[index] = updatedTask
                }
                return updatedTask
            } catch (error) {
                this.error = error.message
                console.error('Failed to update task:', error)
                throw error
            } finally {
                this.loading = false
            }
        },

        // タスクを削除
        async deleteTask(id) {
            this.loading = true
            this.error = null
            try {
                await taskService.deleteTask(id)
                this.tasks = this.tasks.filter(t => t.id !== id)

                // 削除したタスクが展開中だった場合はクリア
                if (this.activeTaskId === id) {
                    this.activeTaskId = null
                }
            } catch (error) {
                this.error = error.message
                console.error('Failed to delete task:', error)
                throw error
            } finally {
                this.loading = false
            }
        },

        // サブタスクを作成
        async createSubtask(taskId, subtaskData) {
            this.error = null
            try {
                const newSubtask = await subtaskService.createSubtask(taskId, subtaskData)

                // タスク一覧を再取得してサブタスクを反映
                await this.fetchTasks()

                return newSubtask
            } catch (error) {
                this.error = error.message
                console.error('Failed to create subtask:', error)
                throw error
            }
        },

        // サブタスクを更新
        async updateSubtask(id, subtaskData) {
            this.error = null
            try {
                const updatedSubtask = await subtaskService.updateSubtask(id, subtaskData)

                // タスク一覧を再取得してサブタスクを反映
                await this.fetchTasks()

                return updatedSubtask
            } catch (error) {
                this.error = error.message
                console.error('Failed to update subtask:', error)
                throw error
            }
        },

        // サブタスクを削除
        async deleteSubtask(id) {
            this.error = null
            try {
                await subtaskService.deleteSubtask(id)

                // タスク一覧を再取得してサブタスクを反映
                await this.fetchTasks()
            } catch (error) {
                this.error = error.message
                console.error('Failed to delete subtask:', error)
                throw error
            }
        },

        // アコーディオンで展開するタスクを設定
        setActiveTask(id) {
            // 同じタスクをクリックした場合は閉じる
            this.activeTaskId = this.activeTaskId === id ? null : id
        },
    }
})