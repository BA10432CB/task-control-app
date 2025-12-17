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
	taskRepo := repository.NewTaskRepository("./data/tasks.json")
	taskUsecase := usecase.NewTaskUsecase(*taskRepo)
	taskHandler := handlers.NewTaskHandler(taskUsecase)

	subtaskRepo := repository.NewSubtaskRepository(taskRepo)
	subtaskUsecase := usecase.NewSubtaskUsecase(subtaskRepo, taskRepo)
	subtaskHandler := handlers.NewSubtaskHandler(subtaskUsecase)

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
		// サブタスク（より具体的なルートを先に登録）
		v1.GET("/tasks/:id/subtasks", subtaskHandler.ListSubtasks)
		v1.POST("/tasks/:id/subtasks", subtaskHandler.CreateSubtask)
		v1.GET("/subtasks/:id", subtaskHandler.GetSubtask)
		v1.PUT("/subtasks/:id", subtaskHandler.UpdateSubtask)
		v1.DELETE("/subtasks/:id", subtaskHandler.DeleteSubtask)
		// v1.PATCH("/subtasks/:id/complete", subtaskHandler.CompleteSubtask)

		// タスク
		v1.GET("/tasks", taskHandler.ListTasks)
		v1.POST("/tasks", taskHandler.CreateTask)
		v1.PUT("/tasks", taskHandler.UpdateTask)
		v1.GET("/tasks/:id", taskHandler.GetTask)
		v1.DELETE("/tasks/:id", taskHandler.DeleteTask)
		// v1.PATCH("/tasks/:id/complete", taskHandler.CompleteTask)
	}

	// サーバー起動
	r.Run(":8080")
}
