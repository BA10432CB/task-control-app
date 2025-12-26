package repository

import (
	"fmt"
	"sync"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

type JSONSubtaskRepository struct {
	taskRepo domain_repo.TaskRepository
	mu       sync.RWMutex
}

func NewJSONSubtaskRepository(taskRepo domain_repo.TaskRepository) *JSONSubtaskRepository {
	return &JSONSubtaskRepository{
		taskRepo: taskRepo,
	}
}

// Create - サブタスク作成
func (r *JSONSubtaskRepository) Create(subtask model.Subtask) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 親タスクを取得
	task, err := r.taskRepo.FindByID(subtask.TaskID)
	if err != nil {
		return err
	}
	if task == nil {
		return fmt.Errorf("parent task not found: %s", subtask.TaskID)
	}

	// サブタスクを追加
	task.Subtasks = append(task.Subtasks, subtask)

	// タスクを更新
	return r.taskRepo.Update(*task)
}

// Update - サブタスク更新
func (r *JSONSubtaskRepository) Update(subtask model.Subtask) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 親タスクを取得
	task, err := r.taskRepo.FindByID(subtask.TaskID)
	if err != nil {
		return err
	}
	if task == nil {
		return fmt.Errorf("parent task not found: %s", subtask.TaskID)
	}

	// 該当サブタスクを更新
	found := false
	for i, st := range task.Subtasks {
		if st.ID == subtask.ID {
			task.Subtasks[i] = subtask
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("subtask not found: %s", subtask.ID)
	}

	// タスクを更新
	return r.taskRepo.Update(*task)
}

// FindByID - ID指定でサブタスク取得
func (r *JSONSubtaskRepository) FindByID(id string) (*model.Subtask, error) {
	// 全タスクを取得
	tasks, err := r.taskRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// サブタスクを探す
	for _, task := range tasks {
		for _, subtask := range task.Subtasks {
			if subtask.ID == id {
				return &subtask, nil
			}
		}
	}

	return nil, nil
}

// FindByTaskID - 親タスクIDでサブタスク一覧取得
func (r *JSONSubtaskRepository) FindByTaskID(taskID string) ([]model.Subtask, error) {
	task, err := r.taskRepo.FindByID(taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return []model.Subtask{}, nil
	}

	return task.Subtasks, nil
}

// Delete - サブタスク削除
func (r *JSONSubtaskRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 全タスクを取得
	tasks, err := r.taskRepo.FindAll()
	if err != nil {
		return err
	}

	// サブタスクを探して削除
	for _, task := range tasks {
		newSubtasks := []model.Subtask{}
		found := false

		for _, subtask := range task.Subtasks {
			if subtask.ID != id {
				newSubtasks = append(newSubtasks, subtask)
			} else {
				found = true
			}
		}

		if found {
			task.Subtasks = newSubtasks
			return r.taskRepo.Update(task)
		}
	}

	return fmt.Errorf("subtask not found: %s", id)
}
