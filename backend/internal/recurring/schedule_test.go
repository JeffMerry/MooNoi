package recurring

import (
	"slices"
	"testing"
	"time"
)

func month(y int, m time.Month) time.Time {
	return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
}

func TestDuePeriods(t *testing.T) {
	bkk := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 9, 0, 0, 0, Bangkok)
	}
	jan := month(2027, 1)

	tests := []struct {
		name  string
		start time.Time
		day   int
		now   time.Time
		want  []time.Time
	}{
		{"ยังไม่ถึงวัน", jan, 5, bkk(2027, 1, 4), nil},
		{"ถึงวันพอดี", jan, 5, bkk(2027, 1, 5), []time.Time{jan}},
		{"ยังไม่ถึงเดือนเริ่ม", month(2027, 2), 1, bkk(2027, 1, 31), nil},
		{"วันที่ 31 ในเดือนกุมภา ก่อนสิ้นเดือน", month(2027, 2), 31, bkk(2027, 2, 27), nil},
		{"วันที่ 31 ในเดือนกุมภา วันสิ้นเดือน", month(2027, 2), 31, bkk(2027, 2, 28), []time.Time{month(2027, 2)}},
		{"ปีอธิกสุรทิน", month(2028, 2), 31, bkk(2028, 2, 28), nil},
		{"เดือนก่อนไม่มีใครเปิดแอป", month(2026, 12), 31, bkk(2027, 1, 1), []time.Time{month(2026, 12)}},
		// 17:30 UTC ของวันที่ 31 ธ.ค. คือ 00:30 ของวันที่ 1 ม.ค. ที่ไทย
		{"ข้ามวันตามเวลาไทย", jan, 1, time.Date(2026, 12, 31, 17, 30, 0, 0, time.UTC), []time.Time{jan}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DuePeriods(tt.start, tt.day, tt.now)
			if !slices.EqualFunc(got, tt.want, time.Time.Equal) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
