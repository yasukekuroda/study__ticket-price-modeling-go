package date

import (
	"testing"
	"time"
)

func TestCinemadateIsWeekday(t *testing.T) {
	tests := []struct {
		name      string
		time      time.Time
		isWeekday bool
	}{
		{
			name:      "月曜日はtrueを返す",
			time:      time.Date(2024, 1, 1, 19, 0, 0, 0, time.UTC), // 2024-01-01 is Monday
			isWeekday: true,
		},
		{
			name:      "火曜日はtrueを返す",
			time:      time.Date(2024, 1, 2, 19, 0, 0, 0, time.UTC), // Tuesday
			isWeekday: true,
		},
		{
			name:      "水曜日はtrueを返す",
			time:      time.Date(2024, 1, 3, 19, 0, 0, 0, time.UTC), // Wednesday
			isWeekday: true,
		},
		{
			name:      "木曜日はtrueを返す",
			time:      time.Date(2024, 1, 4, 19, 0, 0, 0, time.UTC), // Thursday
			isWeekday: true,
		},
		{
			name:      "金曜日はtrueを返す",
			time:      time.Date(2024, 1, 5, 19, 0, 0, 0, time.UTC), // Friday
			isWeekday: true,
		},
		{
			name:      "土曜日はfalseを返す",
			time:      time.Date(2024, 1, 6, 19, 0, 0, 0, time.UTC), // Saturday
			isWeekday: false,
		},
		{
			name:      "日曜日はfalseを返す",
			time:      time.Date(2024, 1, 7, 19, 0, 0, 0, time.UTC), // Sunday
			isWeekday: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cd := &CinemaDate{Time: tt.time}
			if got := cd.IsWeekday(); got != tt.isWeekday {
				t.Errorf("IsWeekday() = %v, want %v", got, tt.isWeekday)
			}
		})
	}
}

func TestCinemadateIsCinemaDay(t *testing.T) {
	tests := []struct {
		name        string
		time        time.Time
		isCinemaDay bool
	}{
		{
			name:        "1日はtrueを返す",
			time:        time.Date(2024, 3, 1, 19, 0, 0, 0, time.UTC),
			isCinemaDay: true,
		},
		{
			name:        "2日はfalseを返す",
			time:        time.Date(2024, 3, 2, 19, 0, 0, 0, time.UTC),
			isCinemaDay: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cd := &CinemaDate{Time: tt.time}
			if got := cd.IsCinemaDay(); got != tt.isCinemaDay {
				t.Errorf("IsCinemaDay() = %v, want %v", got, tt.isCinemaDay)
			}
		})
	}
}

func TestCinemadateIsLateShow(t *testing.T) {
	tests := []struct {
		name       string
		time       time.Time
		isLateShow bool
	}{
		{
			name:       "20時はtrueを返す",
			time:       time.Date(2024, 3, 15, 20, 0, 0, 0, time.UTC),
			isLateShow: true,
		},
		{
			name:       "19時59分はfalseを返す",
			time:       time.Date(2024, 3, 15, 19, 59, 0, 0, time.UTC),
			isLateShow: false,
		},
		{
			name:       "21時はtrueを返す",
			time:       time.Date(2024, 3, 15, 21, 0, 0, 0, time.UTC),
			isLateShow: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cd := &CinemaDate{Time: tt.time}
			if got := cd.IsLateShow(); got != tt.isLateShow {
				t.Errorf("IsLateShow() = %v, want %v", got, tt.isLateShow)
			}
		})
	}
}
