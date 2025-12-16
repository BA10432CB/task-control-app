package main

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/tanakatoshimitsu/task-control-app/backend/handlers"
	"github.com/tanakatoshimitsu/task-control-app/backend/repository"
	"github.com/tanakatoshimitsu/task-control-app/backend/usecase"
)

func main() {
	repo := repository.NewTaskRepository("./data/tasks.json")
	usecase := usecase.NewTaskUsecase(repo)
	handler := handlers.NewTaskHandler(usecase)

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
		v1.GET("/tasks", handler.ListTasks)
		v1.GET("/tasks/:id", handler.GetTask)
		v1.POST("/tasks", handler.CreateTask)
		v1.PUT("/tasks", handler.UpdateTask)
		// v1.PATCH("/tasks/:id/complete", handler.CompleteTask)
		v1.DELETE("/tasks/:id", handler.DeleteTask)
	}

	// サーバー起動
	r.Run(":8080")
}
