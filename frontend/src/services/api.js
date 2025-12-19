import axios from 'axios'

// Axiosインスタンスを作成
const api = axios.create({
    baseURL: 'http://localhost:8080/api',
    timeout: 10000,
    headers: {
        'Content-Type': 'application/json',
    },
})

// リクエストインターセプター（リクエスト送信前の処理）
api.interceptors.request.use(
    (config) => {
        // 必要に応じて認証トークンなどを追加
        // config.headers.Authorization = `Bearer ${token}`
        return config
    },
    (error) => {
        return Promise.reject(error)
    }
)

// レスポンスインターセプター（レスポンス受信後の処理）
api.interceptors.response.use(
    (response) => {
        // 成功時はそのまま返す
        return response
    },
    (error) => {
        // エラー時の共通処理
        if (error.response) {
        // サーバーからエラーレスポンスが返ってきた場合
        console.error('API Error:', error.response.status, error.response.data)
        } else if (error.request) {
        // リクエストは送信されたがレスポンスがない場合
        console.error('Network Error:', error.message)
        } else {
        // リクエスト設定中にエラーが発生した場合
        console.error('Request Error:', error.message)
        }
        return Promise.reject(error)
    }
)

export default api