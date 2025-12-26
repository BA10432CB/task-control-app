package usecase

import (
	"errors"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
	domain_repo "github.com/tanakatoshimitsu/task-control-app/backend/domain/repository"
)

type MeetingUsecase struct {
	repo domain_repo.MeetingRepository
}

func NewMeetingUsecase(repo domain_repo.MeetingRepository) *MeetingUsecase {
	return &MeetingUsecase{repo: repo}
}

// CreateMeeting - 会議新規作成
func (u *MeetingUsecase) CreateMeeting(
	title string,
	startTime string,
	endTime *string,
	location *string,
	description *string,
	recurrence *string,
	taskID *string,
) (*model.Meeting, error) {
	// バリデーション
	if title == "" {
		return nil, errors.New("title is required")
	}

	// StartTimeのパース
	parsedStartTime, err := time.Parse(time.RFC3339, startTime)
	if err != nil {
		return nil, errors.New("invalid start_time format")
	}

	// EndTimeのパース
	var parsedEndTime *time.Time
	if endTime != nil {
		parsed, err := time.Parse(time.RFC3339, *endTime)
		if err != nil {
			return nil, errors.New("invalid end_time format")
		}
		parsedEndTime = &parsed
	}

	// 会議生成
	meeting := model.Meeting{
		ID:           GenerateID(),
		TaskID:       taskID,
		Title:        title,
		StartTime:    parsedStartTime,
		EndTime:      parsedEndTime,
		Location:     location,
		Description:  description,
		Recurrence:   recurrence,
		Notification: nil,   // 今のところ固定
		Attended:     false, // デフォルトは未参加
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Repository呼び出し
	if err := u.repo.Create(meeting); err != nil {
		return nil, err
	}

	return &meeting, nil
}

// UpdateMeeting - 会議更新
func (u *MeetingUsecase) UpdateMeeting(
	id string,
	title string,
	startTime string,
	endTime *string,
	location *string,
	description *string,
	recurrence *string,
	taskID *string,
) (*model.Meeting, error) {
	// 既存の会議を取得
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// StartTimeのパース
	parsedStartTime, err := time.Parse(time.RFC3339, startTime)
	if err != nil {
		return nil, errors.New("invalid start_time format")
	}

	// EndTimeのパース
	var parsedEndTime *time.Time
	if endTime != nil {
		parsed, err := time.Parse(time.RFC3339, *endTime)
		if err != nil {
			return nil, errors.New("invalid end_time format")
		}
		parsedEndTime = &parsed
	}

	// 更新
	updated := model.Meeting{
		ID:           existing.ID,
		TaskID:       taskID,
		Title:        title,
		StartTime:    parsedStartTime,
		EndTime:      parsedEndTime,
		Location:     location,
		Description:  description,
		Recurrence:   recurrence,
		Notification: existing.Notification,
		Attended:     existing.Attended, // Attendedは保持
		CreatedAt:    existing.CreatedAt,
		UpdatedAt:    time.Now(),
	}

	if err := u.repo.Update(updated); err != nil {
		return nil, err
	}

	return &updated, nil
}

// DeleteMeeting - 会議削除
func (u *MeetingUsecase) DeleteMeeting(id string) error {
	return u.repo.Delete(id)
}

// GetMeeting - 会議取得
func (u *MeetingUsecase) GetMeeting(id string) (*model.Meeting, error) {
	return u.repo.FindByID(id)
}

// ListMeetings - 全会議取得
func (u *MeetingUsecase) ListMeetings() ([]model.Meeting, error) {
	return u.repo.FindAll()
}

// ListMeetingsByTaskID - タスクIDで会議取得
func (u *MeetingUsecase) ListMeetingsByTaskID(taskID string) ([]model.Meeting, error) {
	return u.repo.FindByTaskID(taskID)
}

// MarkAsAttended - 会議を参加済みとしてマーク
func (u *MeetingUsecase) MarkAsAttended(id string) (*model.Meeting, error) {
	// 既存の会議を取得
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Attendedをtrueに設定
	existing.Attended = true
	existing.UpdatedAt = time.Now()

	// 更新
	if err := u.repo.Update(*existing); err != nil {
		return nil, err
	}

	return existing, nil
}
