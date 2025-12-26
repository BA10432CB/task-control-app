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

func (h *TaskHandler) ListTasks(c *gin.Context) {
	tasks, err := h.usecase.GetAllTasks()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"tasks": tasks})
}

func (h *TaskHandler) GetTask(c *gin.Context) {
	id := c.Param("id")
	task, err := h.usecase.GetTask(id)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, task)
}

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Priority    int     `json:"priority"`
		DueDate     *string `json:"due_date"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	task, err := h.usecase.CreateTask(req.Title, req.Description, req.Priority, req.DueDate)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, task)
}

func (h *TaskHandler) UpdateTask(c *gin.Context) {
	var req struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Priority    int     `json:"priority"`
		DueDate     *string `json:"due_date"`
		Status      int     `json:"status"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	task, err := h.usecase.UpdateTask(req.ID, req.Title, req.Description, req.Priority, req.DueDate, req.Status)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, task)
}

func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id := c.Param("id")
	if err := h.usecase.DeleteTask(id); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Task deleted successfully"})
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
