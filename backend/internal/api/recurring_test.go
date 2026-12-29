package api

import (
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"moonoi/internal/recurring"
)

func (room *testRoom) setDate(y int, m time.Month, d int) {
	room.server.now = func() time.Time { return time.Date(y, m, d, 9, 0, 0, 0, recurring.Bangkok) }
}

func (room *testRoom) sync() []recurringItem {
	room.t.Helper()
	rec := room.send("POST", "/api/recurring/sync", nil)
	var items []recurringItem
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &items) != nil {
		room.t.Fatalf("sync: %d %s", rec.Code, rec.Body)
	}
	return items
}

func (room *testRoom) wantTitles(want ...string) {
	room.t.Helper()
	var history historyResponse
	if err := json.Unmarshal(room.send("GET", "/api/history", nil).Body.Bytes(), &history); err != nil {
		room.t.Fatal(err)
	}
	var got []string
	for _, e := range history.Expenses {
		got = append(got, e.Title)
	}
	if !slices.Equal(got, want) {
		room.t.Fatalf("รายการ: got %v, want %v", got, want)
	}
}

func TestFixedRecurring(t *testing.T) {
	room := newTestRoom(t)
	a := room.a
	rent := int64(900000)

	room.setDate(2027, 1, 4)
	id := room.call("POST", "/api/recurring", recurringRequest{"ค่าห้อง", &rent, a, 5, false}, 201)
	room.sync()
	room.wantTitles()

	// เปิดแอปพร้อมกันหลายครั้งในวันครบกำหนด ได้รายการเดียว
	room.setDate(2027, 1, 5)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if code := room.send("POST", "/api/recurring/sync", nil).Code; code != 200 {
				t.Errorf("sync ได้ %d", code)
			}
		})
	}
	wg.Wait()
	room.wantTitles("ค่าห้อง ม.ค.")
	room.wantBalances(balance{room.b, a, 300000}, balance{room.c, a, 300000})

	// ลบแล้วไม่ถูกสร้างใหม่ในเดือนเดิม
	var history historyResponse
	_ = json.Unmarshal(room.send("GET", "/api/history", nil).Body.Bytes(), &history)
	room.call("DELETE", fmt.Sprintf("/api/expenses/%d", history.Expenses[0].ID), nil, 200)
	room.sync()
	room.wantTitles()

	// ไม่มีใครเปิดแอปเลยในกุมภา มีนายังได้ครบทั้งสองเดือน
	room.setDate(2027, 3, 6)
	room.sync()
	room.wantTitles("ค่าห้อง ก.พ.", "ค่าห้อง มี.ค.")

	room.call("DELETE", fmt.Sprintf("/api/recurring/%d", id), nil, 200)
	room.setDate(2027, 4, 6)
	if items := room.sync(); len(items) != 0 {
		t.Errorf("เลิกใช้แล้วยังเห็นอยู่: %+v", items)
	}
	room.wantTitles("ค่าห้อง ก.พ.", "ค่าห้อง มี.ค.")
}

func TestVariableRecurring(t *testing.T) {
	room := newTestRoom(t)
	other := newTestRoom(t)

	room.setDate(2027, 1, 20)
	id := room.call("POST", "/api/recurring", recurringRequest{"ค่าน้ำ", nil, room.b, 10, true}, 201)
	if items := room.sync(); len(items[0].MissingPeriods) != 0 {
		t.Fatalf("เริ่มเดือนหน้า แต่ทวงเดือนนี้: %+v", items)
	}

	room.setDate(2027, 2, 10)
	if items := room.sync(); !slices.Equal(items[0].MissingPeriods, []string{"2027-02-01"}) {
		t.Fatalf("got %+v", items)
	}
	room.wantTitles()

	path := fmt.Sprintf("/api/recurring/%d/record", id)
	body := func(period string, amount, by int64) map[string]any {
		return map[string]any{"period": period, "amountSatang": amount, "createdById": by}
	}
	room.call("POST", path, body("2027-03-01", 30000, room.a), 400) // ยังไม่ถึงกำหนด
	room.call("POST", path, body("2027-02-01", 0, room.a), 400)
	other.setDate(2027, 2, 10)
	other.call("POST", path, body("2027-02-01", 30000, other.a), 404)
	room.call("POST", path, body("2027-02-01", 30000, room.a), 201)
	room.call("POST", path, body("2027-02-01", 30000, room.c), 409)

	room.wantTitles("ค่าน้ำ ก.พ.")
	room.wantBalances(balance{room.a, room.b, 10000}, balance{room.c, room.b, 10000})
	if items := room.sync(); len(items[0].MissingPeriods) != 0 {
		t.Errorf("กรอกแล้วยังทวงอยู่: %+v", items)
	}
}
