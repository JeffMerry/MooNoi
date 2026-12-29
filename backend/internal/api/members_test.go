package api

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func path(format string, args ...any) string { return fmt.Sprintf(format, args...) }

func TestRename(t *testing.T) {
	room := newTestRoom(t)
	room.call("PUT", "/api/room", map[string]string{"name": " ห้องใหม่ "}, 200)
	room.call("PUT", "/api/room", map[string]string{"name": ""}, 400)
	room.call("PUT", path("/api/members/%d", room.b), map[string]string{"name": "บี"}, 200)
	room.call("PUT", path("/api/members/%d", room.b), map[string]string{"name": "บี"}, 200) // ชื่อเดิมของตัวเอง
	room.call("PUT", path("/api/members/%d", room.b), map[string]string{"name": "C"}, 409)
	info := room.info()
	if info.Name != "ห้องใหม่" || info.Members[1].Name != "บี" {
		t.Fatalf("%+v", info)
	}
	// แก้คนของห้องอื่นไม่ได้
	other := newTestRoom(t)
	other.call("PUT", path("/api/members/%d", room.b), map[string]string{"name": "X"}, 400)
	other.call("DELETE", path("/api/members/%d", room.b), nil, 404)
	other.call("POST", path("/api/members/%d/restore", room.b), nil, 404)
}

func TestChangeRoomCode(t *testing.T) {
	room := newTestRoom(t)
	oldToken, oldCode := room.token, room.info().InviteCode

	// สองเครื่องกดพร้อมกัน ต้องสำเร็จเครื่องเดียว
	recs := make([]*httptest.ResponseRecorder, 2)
	var wg sync.WaitGroup
	for i := range recs {
		wg.Go(func() { recs[i] = room.send("POST", "/api/room/code", nil) })
	}
	wg.Wait()
	var ok []roomInfo
	for _, rec := range recs {
		var res roomInfo
		if rec.Code == 200 && json.Unmarshal(rec.Body.Bytes(), &res) == nil {
			ok = append(ok, res)
		} else if rec.Code != 401 {
			t.Fatalf("got %d %s", rec.Code, rec.Body)
		}
	}
	if len(ok) != 1 || ok[0].Token == oldToken {
		t.Fatalf("สำเร็จ %d เครื่อง", len(ok))
	}

	room.call("GET", "/api/room", nil, 401) // token เก่าใช้ไม่ได้
	room.call("POST", "/api/rooms/join", map[string]string{"code": oldCode}, 404)
	room.token = ok[0].Token
	if info := room.info(); info.InviteCode == oldCode || len(info.Members) != 3 {
		t.Fatalf("%+v", info)
	}
}

func TestRemoveMember(t *testing.T) {
	room := newTestRoom(t)
	remove := func(id int64, want int) { t.Helper(); room.call("DELETE", path("/api/members/%d", id), nil, want) }
	all := []int64{room.a, room.b, room.c}
	rice := expenseRequest{"ข้าว", 6000, room.a, room.a, all}

	expense := room.call("POST", "/api/expenses", rice, 201)
	remove(room.b, 409) // ยังค้าง
	remove(room.a, 409)

	pay := room.call("POST", "/api/settlements", settlementRequest{room.b, room.a, 2000, 0}, 201)
	remove(room.b, 409) // รอยืนยัน
	room.call("POST", path("/api/settlements/%d/confirm", pay), map[string]int64{"memberId": room.a}, 200)

	amount := int64(9000)
	bill := recurringRequest{Title: "ค่าห้อง", AmountSatang: &amount, PayerID: room.b, DayOfMonth: 1, StartNextMonth: true}
	billID := room.call("POST", "/api/recurring", bill, 201)
	remove(room.b, 409) // เป็นคนจ่ายค่าประจำ
	bill.PayerID = room.a
	room.call("PUT", path("/api/recurring/%d", billID), bill, 200)

	remove(room.b, 200)
	remove(room.b, 200) // กดซ้ำไม่เป็นไร
	if m := room.info().Members[1]; !m.Removed || m.Name != "B" {
		t.Fatalf("%+v", m)
	}

	// ใช้คนที่ออกแล้วในรายการใหม่ไม่ได้ และแก้หรือลบรายการเก่าของเขาไม่ได้
	room.call("POST", "/api/expenses", rice, 400)
	room.call("PUT", path("/api/expenses/%d", expense), expenseRequest{"ข้าว", 3000, room.a, room.a, []int64{room.a, room.c}}, 409)
	room.call("DELETE", path("/api/expenses/%d", expense), nil, 409)
	bill.PayerID = room.b
	room.call("POST", "/api/recurring", bill, 400)
	room.call("PUT", path("/api/members/%d", room.b), map[string]string{"name": "Z"}, 400)
	room.call("POST", "/api/members", map[string]string{"name": "B"}, 409)
	room.wantBalances(balance{room.c, room.a, 2000})

	// ค่าประจำเดือนถัดไปหารเฉพาะคนที่ยังอยู่
	room.server.now = func() time.Time { return time.Now().AddDate(0, 1, 0) }
	room.call("POST", "/api/recurring/sync", nil, 200)
	room.wantBalances(balance{room.c, room.a, 2000 + 4500})

	// กลับเข้าห้องแล้วแก้รายการเก่าได้
	room.call("POST", path("/api/members/%d/restore", room.b), nil, 200)
	room.call("DELETE", path("/api/expenses/%d", expense), nil, 200)
	room.wantBalances(balance{room.a, room.b, 2000}, balance{room.c, room.a, 4500})
}

func TestLastMemberCannotLeave(t *testing.T) {
	room := newTestRoom(t)
	room.call("DELETE", path("/api/members/%d", room.b), nil, 200)
	room.call("DELETE", path("/api/members/%d", room.c), nil, 200)
	room.call("DELETE", path("/api/members/%d", room.a), nil, 409)
}

// เอาคนออกพร้อมกับเพิ่มรายการที่มีคนนั้น ต้องสำเร็จอย่างใดอย่างหนึ่ง
func TestRemoveRacesWithNewExpense(t *testing.T) {
	room := newTestRoom(t)
	for i := range 15 {
		id := room.call("POST", "/api/members", map[string]string{"name": path("M%d", i)}, 201)
		var removed, added int
		var wg sync.WaitGroup
		wg.Go(func() { removed = room.send("DELETE", path("/api/members/%d", id), nil).Code })
		wg.Go(func() {
			added = room.send("POST", "/api/expenses", expenseRequest{"x", 1000, room.a, room.a, []int64{room.a, id}}).Code
		})
		wg.Wait()
		if (removed == 200) == (added == 201) {
			t.Fatalf("removed=%d added=%d", removed, added)
		}
	}
}
