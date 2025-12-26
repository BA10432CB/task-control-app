import { defineStore } from 'pinia'
import { meetingService } from '@/services/meetingService'

export const useMeetingStore = defineStore('meeting', {
    state: () => ({
        meetings: [],       // 会議一覧
        loading: false,     // ローディング状態
        error: null,        // エラー情報
    }),

    getters: {
        // タスクIDで会議を取得
        getMeetingsByTaskId: (state) => {
            return (taskId) => state.meetings.filter(meeting => meeting.task_id === taskId)
        },

        // スタンドアロン会議を取得
        standaloneMeetings: (state) => {
            return state.meetings.filter(meeting => !meeting.task_id)
        },
    },

    actions: {
        // 会議一覧を取得
        async fetchMeetings(taskId = null) {
            this.loading = true
            this.error = null
            try {
                const data = await meetingService.getMeetings(taskId)
                this.meetings = data.meetings || []
            } catch (error) {
                this.error = error
                console.error('Failed to fetch meetings:', error)
            } finally {
                this.loading = false
            }
        },

        // 会議を作成
        async createMeeting(meetingData) {
            this.loading = true
            this.error = null
            try {
                const newMeeting = await meetingService.createMeeting(meetingData)
                this.meetings.push(newMeeting)
                return newMeeting
            } catch (error) {
                this.error = error.message
                console.error('Failed to create meeting:', error)
                throw error
            } finally {
                this.loading = false
            }
        },

        // 会議を更新
        async updateMeeting(meetingData) {
            this.loading = true
            this.error = null
            try {
                const updated = await meetingService.updateMeeting(meetingData)
                const index = this.meetings.findIndex(m => m.id === updated.id)
                if (index !== -1) {
                    this.meetings[index] = updated
                }
                return updated
            } catch (error) {
                this.error = error.message
                console.error('Failed to update meeting:', error)
                throw error
            } finally {
                this.loading = false
            }
        },

        // 会議を削除
        async deleteMeeting(id) {
            this.loading = true
            this.error = null
            try {
                await meetingService.deleteMeeting(id)
                this.meetings = this.meetings.filter(m => m.id !== id)
            } catch (error) {
                this.error = error.message
                console.error('Failed to delete meeting:', error)
                throw error
            } finally {
                this.loading = false
            }
        },

        // 会議を参加済みとしてマーク
        async markAsAttended(id) {
            this.loading = true
            this.error = null
            try {
                const updated = await meetingService.markAsAttended(id)
                const index = this.meetings.findIndex(m => m.id === id)
                if (index !== -1) {
                    this.meetings[index] = updated
                }
                return updated
            } catch (error) {
                this.error = error.message
                console.error('Failed to mark meeting as attended:', error)
                throw error
            } finally {
                this.loading = false
            }
        },
    },
})
