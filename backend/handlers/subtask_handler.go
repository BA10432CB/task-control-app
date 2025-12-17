package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tanakatoshimitsu/task-control-app/backend/usecase"
)

type SubtaskHandler struct {
	usecase *usecase.SubtaskUsecase
}

func NewSubtaskHandler(usecase *usecase.SubtaskUsecase) *SubtaskHandler {
	return &SubtaskHandler{usecase: usecase}
}

// ListSubtasks - 特定タスクのサブタスク一覧
func (h *SubtaskHandler) ListSubtasks(c *gin.Context) {
	taskID := c.Param("id")

	subtasks, err := h.usecase.GetSubtasksByTaskID(taskID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"subtasks": subtasks})
}

// GetSubtask - サブタスク詳細取得
func (h *SubtaskHandler) GetSubtask(c *gin.Context) {
	id := c.Param("id")

	subtask, err := h.usecase.GetSubtask(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if subtask == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subtask not found"})
		return
	}

	c.JSON(http.StatusOK, subtask)
}

// CreateSubtask - サブタスク作成
func (h *SubtaskHandler) CreateSubtask(c *gin.Context) {
	taskID := c.Param("id")

	var req struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		DueDate     *string `json:"due_date"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	subtask, err := h.usecase.CreateSubtask(taskID, req.Title, req.Description, req.DueDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, subtask)
}

// UpdateSubtask - サブタスク更新
func (h *SubtaskHandler) UpdateSubtask(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Status      int     `json:"status"`
		DueDate     *string `json:"due_date"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	subtask, err := h.usecase.UpdateSubtask(id, req.Title, req.Description, req.Status, req.DueDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, subtask)
}

// DeleteSubtask - サブタスク削除
func (h *SubtaskHandler) DeleteSubtask(c *gin.Context) {
	id := c.Param("id")

	if err := h.usecase.DeleteSubtask(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "subtask deleted successfully"})
}
