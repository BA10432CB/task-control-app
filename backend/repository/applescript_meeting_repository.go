package repository

import (
	"github.com/tanakatoshimitsu/task-control-app/backend/applescript"
	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

// AppleScriptMeetingRepository はAppleScript経由でCalendar.appを使用するMeetingRepositoryの実装です
type AppleScriptMeetingRepository struct {
	calendarHelper *applescript.CalendarHelper
}

// interface実装の確認
var _ domain_repo.MeetingRepository = (*AppleScriptMeetingRepository)(nil)

// NewAppleScriptMeetingRepository は新しいAppleScriptMeetingRepositoryを作成します
func NewAppleScriptMeetingRepository() (*AppleScriptMeetingRepository, error) {
	helper := applescript.NewCalendarHelper()
	
	// Tasksカレンダーの存在を確認
	if err := helper.EnsureTasksCalendar(); err != nil {
		return nil, err
	}
	
	return &AppleScriptMeetingRepository{
		calendarHelper: helper,
	}, nil
}

// FindAll は全てのミーティングを取得します
func (r *AppleScriptMeetingRepository) FindAll() ([]model.Meeting, error) {
	return r.calendarHelper.GetAllMeetings()
}

// FindByID は指定されたIDのミーティングを取得します
func (r *AppleScriptMeetingRepository) FindByID(id string) (*model.Meeting, error) {
	return r.calendarHelper.GetMeetingByID(id)
}

// FindByTaskID は指定されたタスクIDに紐づくミーティング一覧を取得します
func (r *AppleScriptMeetingRepository) FindByTaskID(taskID string) ([]model.Meeting, error) {
	return r.calendarHelper.GetMeetingsByTaskID(taskID)
}

// Create は新しいミーティングを作成します
func (r *AppleScriptMeetingRepository) Create(meeting model.Meeting) error {
	return r.calendarHelper.CreateMeeting(meeting)
}

// Update は既存のミーティングを更新します
func (r *AppleScriptMeetingRepository) Update(meeting model.Meeting) error {
	return r.calendarHelper.UpdateMeeting(meeting)
}

// Delete は指定されたIDのミーティングを削除します
func (r *AppleScriptMeetingRepository) Delete(id string) error {
	return r.calendarHelper.DeleteMeeting(id)
}
