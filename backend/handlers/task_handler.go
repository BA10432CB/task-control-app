package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/tanakatoshimitsu/task-control-app/backend/usecase"
)

type TaskHandler struct {
	usecase *usecase.TaskUsecase
}

func NewTaskHandler(usecase *usecase.TaskUsecase) *TaskHandler {
	return &TaskHandler{usecase: usecase}
}

func (h *TaskHandler) GetTasks(c *gin.Context) {
	tasks, err := h.usecase.GetAllTasks()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"tasks": tasks})
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    string `json:"priority"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	task, err := h.usecase.CreateTask(req.Title, req.Description, req.Priority)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, task)
}

// // タスク一覧取得
// func getTasks(c *gin.Context) {
// 	tasks, err := store.LoadTasks()
// 	if err != nil {
// 		c.JSON(500, gin.H{"error": err.Error()})
// 		return
// 	}
// 	c.JSON(200, gin.H{"tasks": tasks})
// }

// // タスク作成
// func createTask(c *gin.Context) {
// 	var newTask models.Task
// 	if err := c.BindJSON(&newTask); err != nil {
// 		c.JSON(400, gin.H{"error": err.Error()})
// 		return
// 	}

// 	// ID生成、CreatedAt設定など
// 	// ...

// 	// 既存タスクを読み込み
// 	tasks, _ := store.LoadTasks()
// 	tasks = append(tasks, newTask)

// 	// 保存
// 	if err := store.SaveTasks(tasks); err != nil {
// 		c.JSON(500, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(201, newTask)
// }
