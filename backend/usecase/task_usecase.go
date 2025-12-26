package usecase

import (
	"errors"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

type TaskUsecase struct {
	repo domain_repo.TaskRepository
}

func NewTaskUsecase(repo domain_repo.TaskRepository) *TaskUsecase {
	return &TaskUsecase{repo: repo}
}

// CreateTask - タスク新規作成
func (u *TaskUsecase) CreateTask(
	title, description string,
	priority int,
	dueDate *string,
) (*model.Task, error) {
	// バリデーション
	if title == "" {
		return nil, errors.New("title is required")
	}

	// DueDateのパース
	var parsedDueDate *time.Time
	if dueDate != nil {
		parsed, err := time.Parse(time.RFC3339, *dueDate)
		if err != nil {
			return nil, err
		}
		parsedDueDate = &parsed
	}

	// タスク生成
	task := model.Task{
		ID:          GenerateID(),
		Title:       title,
		Description: description,
		Status:      model.StatusPending,
		Priority:    model.PriorityType(priority),
		DueDate:     parsedDueDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Repository呼び出し
	if err := u.repo.Create(task); err != nil {
		return nil, err
	}

	return &task, nil
}

func (u *TaskUsecase) UpdateTask(
	id, title, description string,
	priority int,
	dueDate *string,
	status int,
) (*model.Task, error) {
	m, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// DueDateのパース
	var parsedDueDate *time.Time
	if dueDate != nil {
		parsed, err := time.Parse(time.RFC3339, *dueDate)
		if err != nil {
			return nil, err
		}
		parsedDueDate = &parsed
	}

	now := time.Now()
	m.Title = title
	m.Description = description
	m.Priority = model.PriorityType(priority)
	m.DueDate = parsedDueDate
	m.Status = model.StatusType(status)
	m.UpdatedAt = now

	if m.Status == model.StatusCompleted && m.CompletedAt == nil {
		m.CompletedAt = &now
	}

	if err := u.repo.Update(*m); err != nil {
		return nil, err
	}

	return m, nil
}

// DeleteTask - タスク削除
func (u *TaskUsecase) DeleteTask(id string) error {
	return u.repo.Delete(id)
}

func (u *TaskUsecase) GetAllTasks() ([]model.Task, error) {
	return u.repo.FindAll()
}

func (u *TaskUsecase) GetTask(id string) (*model.Task, error) {
	return u.repo.FindByID(id)
}
