package usecase

import (
	"fmt"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
)

type ExportRepository interface {
	ExportAll() (*model.ExportData, error)
	ImportAll(data *model.ExportData, mode model.ImportMode) error
}

type ExportUsecase struct {
	repo ExportRepository
}

func NewExportUsecase(repo ExportRepository) *ExportUsecase {
	return &ExportUsecase{repo: repo}
}

// ExportAllData は全データをエクスポートします
func (u *ExportUsecase) ExportAllData() (*model.ExportData, error) {
	return u.repo.ExportAll()
}

// ImportData はデータをインポートします
func (u *ExportUsecase) ImportData(data *model.ExportData, mode model.ImportMode) error {
	// バリデーション
	if data == nil {
		return fmt.Errorf("import data is nil")
	}

	if data.Tasks == nil || data.Meetings == nil || data.Reminders == nil {
		return fmt.Errorf("import data contains nil collections")
	}

	// インポート実行
	return u.repo.ImportAll(data, mode)
}
