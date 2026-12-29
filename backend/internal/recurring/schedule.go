// Package recurring คำนวณว่าค่าประจำถึงกำหนดเดือนไหนแล้วบ้าง
package recurring

import "time"

// Bangkok ใช้เวลา +7 ตายตัว เพราะไทยไม่มีเวลาออมแสง และไม่ต้องพึ่งข้อมูล timezone ของเครื่อง
var Bangkok = time.FixedZone("Asia/Bangkok", 7*60*60)

// Period คืนวันที่ 1 ของเดือน ตามเวลาไทย
func Period(t time.Time) time.Time {
	t = t.In(Bangkok)
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}

// DueDay คืนวันที่ครบกำหนดของเดือนนั้น ถ้าเดือนไม่มีวันนั้น ใช้วันสุดท้ายของเดือน
func DueDay(period time.Time, dayOfMonth int) int {
	// วันที่ 0 ของเดือนถัดไป คือวันสุดท้ายของเดือนนี้
	lastDay := time.Date(period.Year(), period.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return min(dayOfMonth, lastDay)
}

// DuePeriods คืนทุกเดือนตั้งแต่ start ที่ถึงกำหนดแล้ว
// รวมเดือนก่อนๆ ด้วย เผื่อเดือนนั้นไม่มีใครเปิดแอปหลังวันครบกำหนด
func DuePeriods(start time.Time, dayOfMonth int, now time.Time) []time.Time {
	current := Period(now)
	var periods []time.Time
	for p := start; !p.After(current); p = p.AddDate(0, 1, 0) {
		if p.Equal(current) && now.In(Bangkok).Day() < DueDay(p, dayOfMonth) {
			break
		}
		periods = append(periods, p)
	}
	return periods
}

var thaiMonths = [...]string{"ม.ค.", "ก.พ.", "มี.ค.", "เม.ย.", "พ.ค.", "มิ.ย.",
	"ก.ค.", "ส.ค.", "ก.ย.", "ต.ค.", "พ.ย.", "ธ.ค."}

// MonthName คืนชื่อย่อเดือนภาษาไทย
func MonthName(period time.Time) string {
	return thaiMonths[period.Month()-1]
}
