package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/tanakatoshimitsu/task-control-app/backend/usecase"
)

type ReminderHandler struct {
	usecase *usecase.ReminderUsecase
}

func NewReminderHandler(usecase *usecase.ReminderUsecase) *ReminderHandler {
	return &ReminderHandler{usecase: usecase}
}

// ListReminders - 全リマインダー取得
func (h *ReminderHandler) ListReminders(c *gin.Context) {
	// クエリパラメータでtask_idが指定されている場合、そのタスクのリマインダーのみ取得
	taskID := c.Query("task_id")

	var reminders interface{}
	var err error

	if taskID != "" {
		reminders, err = h.usecase.ListRemindersByTaskID(taskID)
	} else {
		reminders, err = h.usecase.ListReminders()
	}

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"reminders": reminders})
}

// GetReminder - リマインダー取得
func (h *ReminderHandler) GetReminder(c *gin.Context) {
	id := c.Param("id")
	reminder, err := h.usecase.GetReminder(id)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, reminder)
}

// CreateReminder - リマインダー作成
func (h *ReminderHandler) CreateReminder(c *gin.Context) {
	var req struct {
		Title       string  `json:"title"`
		NotifyAt    string  `json:"notify_at"`
		Description *string `json:"description"`
		Recurrence  *string `json:"recurrence"`
		TaskID      *string `json:"task_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	reminder, err := h.usecase.CreateReminder(
		req.Title,
		req.NotifyAt,
		req.Description,
		req.Recurrence,
		req.TaskID,
	)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, reminder)
}

// UpdateReminder - リマインダー更新
func (h *ReminderHandler) UpdateReminder(c *gin.Context) {
	var req struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		NotifyAt    string  `json:"notify_at"`
		Description *string `json:"description"`
		Recurrence  *string `json:"recurrence"`
		TaskID      *string `json:"task_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	reminder, err := h.usecase.UpdateReminder(
		req.ID,
		req.Title,
		req.NotifyAt,
		req.Description,
		req.Recurrence,
		req.TaskID,
	)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, reminder)
}

// DeleteReminder - リマインダー削除
func (h *ReminderHandler) DeleteReminder(c *gin.Context) {
	id := c.Param("id")
	if err := h.usecase.DeleteReminder(id); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Reminder deleted successfully"})
}
