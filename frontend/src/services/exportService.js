import api from './api'

export const exportService = {
    async exportData() {
        const response = await api.get('/export')
        return response.data
    },
    async importData(data, mode = 'merge') {
        const response = await api.post(`/import?mode=${mode}`, data)
        return response.data
    }
}
