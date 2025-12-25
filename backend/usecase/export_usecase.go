package usecase

import (
	"fmt"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	"github.com/tanakatoshimitsu/task-control-app/backend/repository"
)

type ExportUsecase struct {
	repo *repository.ExportRepository
}

func NewExportUsecase(repo *repository.ExportRepository) *ExportUsecase {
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
