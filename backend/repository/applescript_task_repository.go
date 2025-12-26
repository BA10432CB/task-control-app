package repository

import (
	"github.com/tanakatoshimitsu/task-control-app/backend/applescript"
	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

// AppleScriptTaskRepository はAppleScript経由でNotes.appを使用するTaskRepositoryの実装です
type AppleScriptTaskRepository struct {
	notesHelper *applescript.NotesHelper
}

// interface実装の確認
var _ domain_repo.TaskRepository = (*AppleScriptTaskRepository)(nil)

// NewAppleScriptTaskRepository は新しいAppleScriptTaskRepositoryを作成します
func NewAppleScriptTaskRepository() (*AppleScriptTaskRepository, error) {
	helper := applescript.NewNotesHelper()
	
	// Tasksフォルダの存在を確認
	if err := helper.EnsureTasksFolder(); err != nil {
		return nil, err
	}
	
	return &AppleScriptTaskRepository{
		notesHelper: helper,
	}, nil
}

// FindAll は全てのタスクを取得します
func (r *AppleScriptTaskRepository) FindAll() ([]model.Task, error) {
	return r.notesHelper.GetAllTasks()
}

// FindByID は指定されたIDのタスクを取得します
func (r *AppleScriptTaskRepository) FindByID(id string) (*model.Task, error) {
	return r.notesHelper.GetTaskByID(id)
}

// Create は新しいタスクを作成します
func (r *AppleScriptTaskRepository) Create(task model.Task) error {
	return r.notesHelper.CreateTask(task)
}

// Update は既存のタスクを更新します
func (r *AppleScriptTaskRepository) Update(task model.Task) error {
	return r.notesHelper.UpdateTask(task)
}

// Delete は指定されたIDのタスクを削除します
func (r *AppleScriptTaskRepository) Delete(id string) error {
	return r.notesHelper.DeleteTask(id)
}
