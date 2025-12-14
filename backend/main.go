package main

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// CORS設定
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// ヘルスチェックエンドポイント
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Task Control API is running",
		})
	})

	// API v1 グループ
	v1 := r.Group("/api")
	{
		// タスク関連エンドポイント（仮）
		v1.GET("/tasks", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"tasks": []string{},
			})
		})
	}

	// サーバー起動
	r.Run(":8080")
}
