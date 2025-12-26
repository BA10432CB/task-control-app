package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/tanakatoshimitsu/task-control-app/backend/usecase"
)

type MeetingHandler struct {
	usecase *usecase.MeetingUsecase
}

func NewMeetingHandler(usecase *usecase.MeetingUsecase) *MeetingHandler {
	return &MeetingHandler{usecase: usecase}
}

// ListMeetings - 全会議取得
func (h *MeetingHandler) ListMeetings(c *gin.Context) {
	// クエリパラメータでtask_idが指定されている場合、そのタスクの会議のみ取得
	taskID := c.Query("task_id")

	var meetings interface{}
	var err error

	if taskID != "" {
		meetings, err = h.usecase.ListMeetingsByTaskID(taskID)
	} else {
		meetings, err = h.usecase.ListMeetings()
	}

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"meetings": meetings})
}

// GetMeeting - 会議取得
func (h *MeetingHandler) GetMeeting(c *gin.Context) {
	id := c.Param("id")
	meeting, err := h.usecase.GetMeeting(id)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, meeting)
}

// CreateMeeting - 会議作成
func (h *MeetingHandler) CreateMeeting(c *gin.Context) {
	var req struct {
		Title       string  `json:"title"`
		StartTime   string  `json:"start_time"`
		EndTime     *string `json:"end_time"`
		Location    *string `json:"location"`
		Description *string `json:"description"`
		Recurrence  *string `json:"recurrence"`
		TaskID      *string `json:"task_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	meeting, err := h.usecase.CreateMeeting(
		req.Title,
		req.StartTime,
		req.EndTime,
		req.Location,
		req.Description,
		req.Recurrence,
		req.TaskID,
	)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, meeting)
}

// UpdateMeeting - 会議更新
func (h *MeetingHandler) UpdateMeeting(c *gin.Context) {
	var req struct {
		ID          string  `json:"id"`
		Title       string  `json:"title"`
		StartTime   string  `json:"start_time"`
		EndTime     *string `json:"end_time"`
		Location    *string `json:"location"`
		Description *string `json:"description"`
		Recurrence  *string `json:"recurrence"`
		TaskID      *string `json:"task_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	meeting, err := h.usecase.UpdateMeeting(
		req.ID,
		req.Title,
		req.StartTime,
		req.EndTime,
		req.Location,
		req.Description,
		req.Recurrence,
		req.TaskID,
	)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, meeting)
}

// DeleteMeeting - 会議削除
func (h *MeetingHandler) DeleteMeeting(c *gin.Context) {
	id := c.Param("id")
	if err := h.usecase.DeleteMeeting(id); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Meeting deleted successfully"})
}

// MarkAsAttended - 会議を参加済みとしてマーク
func (h *MeetingHandler) MarkAsAttended(c *gin.Context) {
	id := c.Param("id")
	meeting, err := h.usecase.MarkAsAttended(id)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, meeting)
}
