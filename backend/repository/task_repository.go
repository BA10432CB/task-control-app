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

// type JSONTaskRepository struct {
// 	filePath string
// 	mu       sync.RWMutex // 並行アクセスを防ぐためのmutex
// }

func NewTaskRepository(filePath string) *TaskRepository {
	return &TaskRepository{
		filePath: filePath,
		mu:       sync.RWMutex{},
	}
}

// タスク一覧を取得
func (r *TaskRepository) FindAll() ([]model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// ファイル読み込み
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Task{}, nil // ファイルが存在しない場合は空のスライスを返す
		}
		return nil, err
	}

	// 空ファイルの場合
	if len(data) == 0 {
		return []model.Task{}, nil
	}

	// JSONデコード
	var tasks []model.Task
	if err = json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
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

func (r *TaskRepository) Save(task model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// 既存タスク読み込み
	tasks, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	// 既存タスクの更新 or 新規登録
	found := false
	for i, t := range tasks {
		if t.ID == task.ID {
			tasks[i] = task
			found = true
			break
		}
	}
	if !found {
		tasks = append(tasks, task)
	}

	// JSONエンコード
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	// ファイルに書き込み
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *TaskRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	tasks, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	// 該当タスクを除外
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

	// 保存
	data, err := json.MarshalIndent(newTasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}
