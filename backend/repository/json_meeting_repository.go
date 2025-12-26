package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

// JSONMeetingRepository はJSONファイルベースのMeetingRepositoryの実装です
type JSONMeetingRepository struct {
	filePath string
	mu       sync.RWMutex // 並行アクセスを防ぐためのmutex
}

// interface実装の確認
var _ domain_repo.MeetingRepository = (*JSONMeetingRepository)(nil)

func NewJSONMeetingRepository(filePath string) *JSONMeetingRepository {
	return &JSONMeetingRepository{
		filePath: filePath,
		mu:       sync.RWMutex{},
	}
}

// FindAll - 全件取得
func (r *JSONMeetingRepository) FindAll() ([]model.Meeting, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.findAllWithoutLock()
}

// FindByID - ID指定で取得
func (r *JSONMeetingRepository) FindByID(id string) (*model.Meeting, error) {
	meetings, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	for _, meeting := range meetings {
		if meeting.ID == id {
			return &meeting, nil
		}
	}

	return nil, fmt.Errorf("meeting not found: %s", id)
}

// FindByTaskID - タスクIDで会議を取得
func (r *JSONMeetingRepository) FindByTaskID(taskID string) ([]model.Meeting, error) {
	meetings, err := r.FindAll()
	if err != nil {
		return nil, err
	}

	var result []model.Meeting
	for _, meeting := range meetings {
		if meeting.TaskID != nil && *meeting.TaskID == taskID {
			result = append(result, meeting)
		}
	}

	return result, nil
}

// ロックなしで読み込み（内部用）
func (r *JSONMeetingRepository) findAllWithoutLock() ([]model.Meeting, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Meeting{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return []model.Meeting{}, nil
	}

	var meetings []model.Meeting
	if err := json.Unmarshal(data, &meetings); err != nil {
		return nil, err
	}

	return meetings, nil
}

// saveWithoutLock - ロックなしで保存
func (r *JSONMeetingRepository) saveWithoutLock(meetings []model.Meeting) error {
	data, err := json.MarshalIndent(meetings, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}

// Create - 会議を作成
func (r *JSONMeetingRepository) Create(meeting model.Meeting) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	meetings, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	// 重複チェック
	for _, m := range meetings {
		if m.ID == meeting.ID {
			return fmt.Errorf("meeting already exists: %s", meeting.ID)
		}
	}

	meetings = append(meetings, meeting)
	return r.saveWithoutLock(meetings)
}

// Update - 会議を更新
func (r *JSONMeetingRepository) Update(meeting model.Meeting) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	meetings, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	// 存在チェック & 更新
	found := false
	for i, m := range meetings {
		if m.ID == meeting.ID {
			meetings[i] = meeting
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("meeting not found: %s", meeting.ID)
	}

	return r.saveWithoutLock(meetings)
}

// Delete - 会議を削除
func (r *JSONMeetingRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	meetings, err := r.findAllWithoutLock()
	if err != nil {
		return err
	}

	newMeetings := []model.Meeting{}
	found := false
	for _, meeting := range meetings {
		if meeting.ID != id {
			newMeetings = append(newMeetings, meeting)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("meeting not found: %s", id)
	}

	return r.saveWithoutLock(newMeetings)
}
