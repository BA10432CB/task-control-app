package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
	"github.com/tanakatoshimitsu/task-control-app/backend/handlers"
	"github.com/tanakatoshimitsu/task-control-app/backend/repository"
	"github.com/tanakatoshimitsu/task-control-app/backend/usecase"
)

func main() {
	// STORAGE_MODE環境変数でリポジトリ実装を切り替え
	// json（デフォルト）: JSONファイルベース（開発用）
	// applescript: macOSアプリ連携（本番用）
	storageMode := os.Getenv("STORAGE_MODE")
	if storageMode == "" {
		storageMode = "json" // デフォルトはJSON
	}

	log.Printf("Starting with storage mode: %s", storageMode)

	var taskRepo domain_repo.TaskRepository
	var meetingRepo domain_repo.MeetingRepository
	var reminderRepo domain_repo.ReminderRepository

	if storageMode == "applescript" {
		// AppleScript実装のリポジトリを作成
		var err error
		taskRepo, err = repository.NewAppleScriptTaskRepository()
		if err != nil {
			log.Fatalf("Failed to create AppleScriptTaskRepository: %v", err)
		}

		meetingRepo, err = repository.NewAppleScriptMeetingRepository()
		if err != nil {
			log.Fatalf("Failed to create AppleScriptMeetingRepository: %v", err)
		}

		reminderRepo, err = repository.NewAppleScriptReminderRepository()
		if err != nil {
			log.Fatalf("Failed to create AppleScriptReminderRepository: %v", err)
		}

		log.Println("Using AppleScript repositories (macOS app integration)")
	} else {
		// JSON実装のリポジトリを作成
		taskRepo = repository.NewJSONTaskRepository("./data/tasks.json")
		meetingRepo = repository.NewJSONMeetingRepository("./data/meetings.json")
		reminderRepo = repository.NewJSONReminderRepository("./data/reminders.json")

		log.Println("Using JSON repositories (file-based storage)")
	}

	// Usecaseとハンドラーの作成（リポジトリ実装に依存しない）
	taskUsecase := usecase.NewTaskUsecase(taskRepo)
	taskHandler := handlers.NewTaskHandler(taskUsecase)

	subtaskRepo := repository.NewJSONSubtaskRepository(taskRepo)
	subtaskUsecase := usecase.NewSubtaskUsecase(subtaskRepo, taskRepo)
	subtaskHandler := handlers.NewSubtaskHandler(subtaskUsecase)

	meetingUsecase := usecase.NewMeetingUsecase(meetingRepo)
	meetingHandler := handlers.NewMeetingHandler(meetingUsecase)

	reminderUsecase := usecase.NewReminderUsecase(reminderRepo)
	reminderHandler := handlers.NewReminderHandler(reminderUsecase)

	// エクスポート/インポート（JSON実装のみサポート）
	exportRepo := repository.NewJSONExportRepository(taskRepo, meetingRepo, reminderRepo)
	exportUsecase := usecase.NewExportUsecase(exportRepo)
	exportHandler := handlers.NewExportHandler(exportUsecase)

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

		// 会議
		v1.GET("/meetings", meetingHandler.ListMeetings)       // ?task_id=xxx でフィルタリング可能
		v1.POST("/meetings", meetingHandler.CreateMeeting)
		v1.GET("/meetings/:id", meetingHandler.GetMeeting)
		v1.PUT("/meetings/:id", meetingHandler.UpdateMeeting)
		v1.PATCH("/meetings/:id/attended", meetingHandler.MarkAsAttended) // 参加済みマーク
		v1.DELETE("/meetings/:id", meetingHandler.DeleteMeeting)

		// リマインダー
		v1.GET("/reminders", reminderHandler.ListReminders)      // ?task_id=xxx でフィルタリング可能
		v1.POST("/reminders", reminderHandler.CreateReminder)
		v1.GET("/reminders/:id", reminderHandler.GetReminder)
		v1.PUT("/reminders/:id", reminderHandler.UpdateReminder)
		v1.DELETE("/reminders/:id", reminderHandler.DeleteReminder)

		// エクスポート/インポート
		v1.GET("/export", exportHandler.ExportData)
		v1.POST("/import", exportHandler.ImportData) // ?mode=replace|merge|update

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
