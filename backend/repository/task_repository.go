package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
)

type TaskRepository struct {
	filePath string
	mu       sync.RWMutex // 並行アクセスを防ぐためのmutex
}

func NewTaskRepository(filePath string) *TaskRepository {
	return &TaskRepository{
		filePath: filePath,
		mu:       sync.RWMutex{},
	}
}

// タスク一覧を取得
// FindAll - 全件取得
func (r *TaskRepository) FindAll() ([]model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.findAllWithoutLock()
}

// ID指定でタスク取得
// 将来的にデータが大量になった場合、goroutineで並列化することも検討
func (r *TaskRepository) FindByID(id string) (*model.Task, error) {
	tasks, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	for _, task := range tasks {
		if task.ID == id {
			return &task, nil
		}
	}

	return nil, fmt.Errorf("task not found: %s", id)
}

// ロックなしで読み込み（内部用）
func (r *TaskRepository) findAllWithoutLock() ([]model.Task, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Task{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return []model.Task{}, nil
	}

	var tasks []model.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}

// saveWithoutLock - ロックなしで保存
func (r *TaskRepository) saveWithoutLock(tasks []model.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}

// Create - タスクを配列に追加する
func (r *TaskRepository) Create(task model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tasks, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	// 重複チェック
	for _, t := range tasks {
		if t.ID == task.ID {
			return fmt.Errorf("task already exists: %s", task.ID)
		}
	}

	tasks = append(tasks, task)
	return r.saveWithoutLock(tasks)
}

// Update - タスクを置き換えるだけ
func (r *TaskRepository) Update(task model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tasks, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	// 存在チェック & 更新
	found := false
	for i, t := range tasks {
		if t.ID == task.ID {
			tasks[i] = task
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("task not found: %s", task.ID)
	}

	return r.saveWithoutLock(tasks)
}

// Delete - IDを除外して保存
func (r *TaskRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tasks, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	newTasks := []model.Task{}
	found := false
	for _, task := range tasks {
		if task.ID != id {
			newTasks = append(newTasks, task)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("task not found: %s", id)
	}

	return r.saveWithoutLock(newTasks)
}
