package applescript

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/tanakatoshimitsu/task-control-app/backend/domain/model"
)

// CalendarHelper はCalendar.appとのやり取りを行うヘルパーです
type CalendarHelper struct {
	executor *Executor
}

// NewCalendarHelper は新しいCalendarHelperを作成します
func NewCalendarHelper() *CalendarHelper {
	return &CalendarHelper{
		executor: NewExecutor(),
	}
}

// CreateMeeting はCalendar.appに新しいミーティングを作成します
func (c *CalendarHelper) CreateMeeting(meeting model.Meeting) error {
	// ミーティング情報をJSON形式で埋め込む
	meetingData, err := json.Marshal(meeting)
	if err != nil {
		return fmt.Errorf("failed to marshal meeting: %w", err)
	}

	// 説明フィールドにJSONデータを埋め込む
	description := fmt.Sprintf("MEETING_DATA_START\n%s\nMEETING_DATA_END", string(meetingData))

	// 開始時刻と終了時刻
	endTime := meeting.StartTime
	if meeting.EndTime != nil {
		endTime = *meeting.EndTime
	}

	// AppleScriptで日付を作成（各コンポーネントを個別に設定）
	script := fmt.Sprintf(`
		tell application "Calendar"
			tell calendar "Tasks"
				-- 開始時刻の設定
				set startYear to %d
				set startMonth to %d
				set startDay to %d
				set startHour to %d
				set startMinute to %d
				set startSecond to %d

				-- 終了時刻の設定
				set endYear to %d
				set endMonth to %d
				set endDay to %d
				set endHour to %d
				set endMinute to %d
				set endSecond to %d

				-- 日付オブジェクトを作成
				set startDate to current date
				set year of startDate to startYear
				set month of startDate to startMonth
				set day of startDate to startDay
				set hours of startDate to startHour
				set minutes of startDate to startMinute
				set seconds of startDate to startSecond

				set endDate to current date
				set year of endDate to endYear
				set month of endDate to endMonth
				set day of endDate to endDay
				set hours of endDate to endHour
				set minutes of endDate to endMinute
				set seconds of endDate to endSecond

				-- イベントを作成
				make new event with properties {summary:%s, start date:startDate, end date:endDate, description:%s}
			end tell
		end tell
	`,
		meeting.StartTime.Year(), int(meeting.StartTime.Month()), meeting.StartTime.Day(),
		meeting.StartTime.Hour(), meeting.StartTime.Minute(), meeting.StartTime.Second(),
		endTime.Year(), int(endTime.Month()), endTime.Day(),
		endTime.Hour(), endTime.Minute(), endTime.Second(),
		c.executor.QuoteString(meeting.Title), c.executor.QuoteString(description))

	_, err = c.executor.Execute(script)
	return err
}

// GetAllMeetings はCalendar.appから全てのミーティングを取得します
func (c *CalendarHelper) GetAllMeetings() ([]model.Meeting, error) {
	script := `
		tell application "Calendar"
			tell calendar "Tasks"
				set eventList to every event
				set output to ""
				repeat with anEvent in eventList
					set output to output & "EVENT_START\n"
					set output to output & description of anEvent & "\n"
					set output to output & "EVENT_END\n"
				end repeat
				return output
			end tell
		end tell
	`
	
	output, err := c.executor.Execute(script)
	if err != nil {
		return nil, err
	}
	
	return c.parseMeetingsFromEvents(output)
}

// GetMeetingByID はCalendar.appから指定されたIDのミーティングを取得します
func (c *CalendarHelper) GetMeetingByID(id string) (*model.Meeting, error) {
	meetings, err := c.GetAllMeetings()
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

// GetMeetingsByTaskID はCalendar.appから指定されたタスクIDに紐づくミーティングを取得します
func (c *CalendarHelper) GetMeetingsByTaskID(taskID string) ([]model.Meeting, error) {
	allMeetings, err := c.GetAllMeetings()
	if err != nil {
		return nil, err
	}
	
	var meetings []model.Meeting
	for _, meeting := range allMeetings {
		if meeting.TaskID != nil && *meeting.TaskID == taskID {
			meetings = append(meetings, meeting)
		}
	}
	
	return meetings, nil
}

// UpdateMeeting はCalendar.appのミーティングを更新します
func (c *CalendarHelper) UpdateMeeting(meeting model.Meeting) error {
	// 既存のイベントを削除して新しいイベントを作成する方式
	if err := c.DeleteMeeting(meeting.ID); err != nil {
		// 削除失敗しても続行（イベントが存在しない可能性）
	}
	
	return c.CreateMeeting(meeting)
}

// DeleteMeeting はCalendar.appからミーティングを削除します
func (c *CalendarHelper) DeleteMeeting(id string) error {
	script := fmt.Sprintf(`
		tell application "Calendar"
			tell calendar "Tasks"
				set eventList to every event
				repeat with anEvent in eventList
					set eventDesc to description of anEvent
					if eventDesc contains %s then
						delete anEvent
						return "deleted"
					end if
				end repeat
				return "not found"
			end tell
		end tell
	`, c.executor.QuoteString(id))
	
	output, err := c.executor.Execute(script)
	if err != nil {
		return err
	}
	
	if strings.TrimSpace(output) == "not found" {
		return fmt.Errorf("meeting not found: %s", id)
	}
	
	return nil
}

// parseMeetingsFromEvents はCalendar.appの出力からミーティングを抽出します
func (c *CalendarHelper) parseMeetingsFromEvents(output string) ([]model.Meeting, error) {
	var meetings []model.Meeting
	
	// EVENT_START と EVENT_END で区切られた各イベントを処理
	events := strings.Split(output, "EVENT_START")
	for _, eventSection := range events {
		if !strings.Contains(eventSection, "EVENT_END") {
			continue
		}
		
		// EVENT_ENDより前の部分を取得
		eventDesc := strings.Split(eventSection, "EVENT_END")[0]
		eventDesc = strings.TrimSpace(eventDesc)
		
		// MEETING_DATA_START と MEETING_DATA_END の間のJSONデータを抽出
		if !strings.Contains(eventDesc, "MEETING_DATA_START") || !strings.Contains(eventDesc, "MEETING_DATA_END") {
			continue
		}
		
		startIdx := strings.Index(eventDesc, "MEETING_DATA_START") + len("MEETING_DATA_START")
		endIdx := strings.Index(eventDesc, "MEETING_DATA_END")
		
		if startIdx >= endIdx {
			continue
		}
		
		jsonData := strings.TrimSpace(eventDesc[startIdx:endIdx])
		
		var meeting model.Meeting
		if err := json.Unmarshal([]byte(jsonData), &meeting); err != nil {
			// パースエラーはスキップ
			continue
		}
		
		meetings = append(meetings, meeting)
	}
	
	return meetings, nil
}

// EnsureTasksCalendar はCalendar.appにTasksカレンダーが存在することを確認します
func (c *CalendarHelper) EnsureTasksCalendar() error {
	script := `
		tell application "Calendar"
			try
				calendar "Tasks"
			on error
				make new calendar with properties {name:"Tasks"}
			end try
		end tell
	`
	
	_, err := c.executor.Execute(script)
	return err
}

// formatDateForAppleScript は時刻をAppleScript用にフォーマットします
func (c *CalendarHelper) formatDateForAppleScript(t time.Time) string {
	// AppleScriptの日付形式: "Tuesday, January 1, 2024 at 12:00:00 PM"
	return t.Format("Monday, January 2, 2006 at 3:04:05 PM")
}
