package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	"github.com/tanakatoshimitsu/task-control-app/backend/usecase"
)

type ExportHandler struct {
	usecase *usecase.ExportUsecase
}

func NewExportHandler(usecase *usecase.ExportUsecase) *ExportHandler {
	return &ExportHandler{usecase: usecase}
}

// ExportData は全データをエクスポートします
func (h *ExportHandler) ExportData(c *gin.Context) {
	data, err := h.usecase.ExportAllData()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, data)
}

// ImportData はデータをインポートします
func (h *ExportHandler) ImportData(c *gin.Context) {
	// クエリパラメータからモードを取得（デフォルトはmerge）
	modeStr := c.DefaultQuery("mode", "merge")
	mode := model.ImportMode(modeStr)

	// モードのバリデーション
	if mode != model.ImportModeReplace &&
		mode != model.ImportModeMerge &&
		mode != model.ImportModeUpdate {
		c.JSON(400, gin.H{"error": "invalid import mode. use 'replace', 'merge', or 'update'"})
		return
	}

	var data model.ExportData
	if err := c.BindJSON(&data); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := h.usecase.ImportData(&data, mode); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Data imported successfully",
		"mode":    mode,
		"summary": gin.H{
			"tasks":     len(data.Tasks),
			"meetings":  len(data.Meetings),
			"reminders": len(data.Reminders),
		},
	})
}
