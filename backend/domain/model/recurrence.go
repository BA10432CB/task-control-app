package model

import (
	"encoding/json"
	"fmt"
	"time"
)

// Recurrence は繰り返し設定を表す構造体です
type Recurrence struct {
	Pattern    string     `json:"pattern"`                // "daily", "weekly", "monthly", "custom"
	Days       []int      `json:"days,omitempty"`         // Weekly: [0,2,4] = 月水金 (0=月曜)
	DayOfMonth int        `json:"day_of_month,omitempty"` // Monthly: 15 = 毎月15日
	Interval   int        `json:"interval,omitempty"`     // Custom: 2 = 2日ごと
	EndDate    *time.Time `json:"end_date,omitempty"`     // 終了日（オプション）
}

// ParseRecurrence はJSON文字列から繰り返し設定をパースします
func ParseRecurrence(jsonStr string) (*Recurrence, error) {
	if jsonStr == "" {
		return nil, nil
	}

	var rec Recurrence
	if err := json.Unmarshal([]byte(jsonStr), &rec); err != nil {
		return nil, err
	}

	if err := rec.Validate(); err != nil {
		return nil, err
	}

	return &rec, nil
}

// Validate は繰り返し設定の妥当性を検証します
func (r *Recurrence) Validate() error {
	switch r.Pattern {
	case "daily":
		// OK
	case "weekly":
		if len(r.Days) == 0 {
			return fmt.Errorf("weekly pattern requires days")
		}
		for _, day := range r.Days {
			if day < 0 || day > 6 {
				return fmt.Errorf("invalid day: %d (must be 0-6)", day)
			}
		}
	case "monthly":
		if r.DayOfMonth < 1 || r.DayOfMonth > 31 {
			return fmt.Errorf("invalid day_of_month: %d (must be 1-31)", r.DayOfMonth)
		}
	case "custom":
		if r.Interval < 1 {
			return fmt.Errorf("interval must be >= 1")
		}
	default:
		return fmt.Errorf("unknown pattern: %s", r.Pattern)
	}
	return nil
}

// GetNextOccurrence は現在時刻から次の発生日時を計算します
func (r *Recurrence) GetNextOccurrence(current time.Time) (*time.Time, error) {
	if r == nil {
		return nil, nil
	}

	// 終了日チェック
	if r.EndDate != nil && current.After(*r.EndDate) {
		return nil, nil
	}

	var next time.Time

	switch r.Pattern {
	case "daily":
		next = current.AddDate(0, 0, 1)
	case "weekly":
		next = r.getNextWeeklyOccurrence(current)
	case "monthly":
		next = r.getNextMonthlyOccurrence(current)
	case "custom":
		next = current.AddDate(0, 0, r.Interval)
	default:
		return nil, fmt.Errorf("unknown pattern: %s", r.Pattern)
	}

	// 終了日チェック
	if r.EndDate != nil && next.After(*r.EndDate) {
		return nil, nil
	}

	return &next, nil
}

// getNextWeeklyOccurrence は週次繰り返しの次の発生日時を計算します
func (r *Recurrence) getNextWeeklyOccurrence(current time.Time) time.Time {
	// 現在の曜日を取得（0=日曜, 1=月曜, ..., 6=土曜）
	currentWeekday := int(current.Weekday())
	// 0=月曜に変換（0=月曜, 1=火曜, ..., 6=日曜）
	currentWeekday = (currentWeekday + 6) % 7

	// Days配列をソート（昇順）
	sortedDays := make([]int, len(r.Days))
	copy(sortedDays, r.Days)
	for i := 0; i < len(sortedDays)-1; i++ {
		for j := i + 1; j < len(sortedDays); j++ {
			if sortedDays[i] > sortedDays[j] {
				sortedDays[i], sortedDays[j] = sortedDays[j], sortedDays[i]
			}
		}
	}

	// 今週の残りの日で次の発生日を探す
	for _, day := range sortedDays {
		if day > currentWeekday {
			daysToAdd := day - currentWeekday
			return current.AddDate(0, 0, daysToAdd)
		}
	}

	// 今週に該当日がなければ、来週の最初の日
	daysToAdd := 7 - currentWeekday + sortedDays[0]
	return current.AddDate(0, 0, daysToAdd)
}

// getNextMonthlyOccurrence は月次繰り返しの次の発生日時を計算します
func (r *Recurrence) getNextMonthlyOccurrence(current time.Time) time.Time {
	year, month, day := current.Date()
	hour, min, sec := current.Clock()
	loc := current.Location()

	// 今月の指定日がまだ来ていない場合
	if day < r.DayOfMonth {
		// 今月の指定日が存在するか確認
		targetDate := time.Date(year, month, r.DayOfMonth, hour, min, sec, 0, loc)
		// 月末を超えていないかチェック
		if targetDate.Month() == month {
			return targetDate
		}
	}

	// 来月の指定日
	nextMonth := month + 1
	nextYear := year
	if nextMonth > 12 {
		nextMonth = 1
		nextYear++
	}

	targetDate := time.Date(nextYear, nextMonth, r.DayOfMonth, hour, min, sec, 0, loc)
	// 月末を超えた場合は翌月の同じ日
	if targetDate.Month() != nextMonth {
		// 月末にする
		targetDate = time.Date(nextYear, nextMonth+1, 0, hour, min, sec, 0, loc)
	}

	return targetDate
}

// ToJSON は繰り返し設定をJSON文字列に変換します
func (r *Recurrence) ToJSON() (string, error) {
	if r == nil {
		return "", nil
	}

	jsonData, err := json.Marshal(r)
	if err != nil {
		return "", err
	}

	return string(jsonData), nil
}
