import { defineStore } from 'pinia'
import { reminderService } from '@/services/reminderService'

export const useReminderStore = defineStore('reminder', {
    state: () => ({
        reminders: [],      // リマインダー一覧
        loading: false,     // ローディング状態
        error: null,        // エラー情報
    }),

    getters: {
        // タスクIDでリマインダーを取得
        getRemindersByTaskId: (state) => {
            return (taskId) => state.reminders.filter(reminder => reminder.task_id === taskId)
        },

        // スタンドアロンリマインダーを取得
        standaloneReminders: (state) => {
            return state.reminders.filter(reminder => !reminder.task_id)
        },
    },

    actions: {
        // リマインダー一覧を取得
        async fetchReminders(taskId = null) {
            this.loading = true
            this.error = null
            try {
                const data = await reminderService.getReminders(taskId)
                this.reminders = data.reminders || []
            } catch (error) {
                this.error = error
                console.error('Failed to fetch reminders:', error)
            } finally {
                this.loading = false
            }
        },

        // リマインダーを作成
        async createReminder(reminderData) {
            this.loading = true
            this.error = null
            try {
                const newReminder = await reminderService.createReminder(reminderData)
                this.reminders.push(newReminder)
                return newReminder
            } catch (error) {
                this.error = error.message
                console.error('Failed to create reminder:', error)
                throw error
            } finally {
                this.loading = false
            }
        },

        // リマインダーを更新
        async updateReminder(reminderData) {
            this.loading = true
            this.error = null
            try {
                const updated = await reminderService.updateReminder(reminderData)
                const index = this.reminders.findIndex(r => r.id === updated.id)
                if (index !== -1) {
                    this.reminders[index] = updated
                }
                return updated
            } catch (error) {
                this.error = error.message
                console.error('Failed to update reminder:', error)
                throw error
            } finally {
                this.loading = false
            }
        },

        // リマインダーを削除
        async deleteReminder(id) {
            this.loading = true
            this.error = null
            try {
                await reminderService.deleteReminder(id)
                this.reminders = this.reminders.filter(r => r.id !== id)
            } catch (error) {
                this.error = error.message
                console.error('Failed to delete reminder:', error)
                throw error
            } finally {
                this.loading = false
            }
        },
    },
})
