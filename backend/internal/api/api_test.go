package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// test ชุดนี้ใช้ฐานข้อมูลจริง ถ้าไม่ได้ตั้ง TEST_DATABASE_URL จะถูกข้าม
type testRoom struct {
	t       *testing.T
	server  *server
	handler http.Handler
	token   string
	a, b, c int64
}

func newTestRoom(t *testing.T) *testRoom {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("ไม่ได้ตั้ง TEST_DATABASE_URL")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	srv := &server{db: pool, now: time.Now}
	room := &testRoom{t: t, server: srv, handler: srv.routes("http://test")}
	rec := room.send("POST", "/api/rooms", map[string]string{"name": "test", "memberName": "A"})
	var created struct {
		Token    string `json:"token"`
		MemberID int64  `json:"memberId"`
	}
	if rec.Code != 201 || json.Unmarshal(rec.Body.Bytes(), &created) != nil {
		t.Fatalf("สร้างห้อง: %d %s", rec.Code, rec.Body)
	}
	room.token, room.a = created.Token, created.MemberID
	room.b = room.call("POST", "/api/members", map[string]string{"name": "B"}, 201)
	room.c = room.call("POST", "/api/members", map[string]string{"name": "C"}, 201)
	return room
}

func (room *testRoom) send(method, path string, body any) *httptest.ResponseRecorder {
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(data))
	req.Header.Set("X-Room-Token", room.token)
	rec := httptest.NewRecorder()
	room.handler.ServeHTTP(rec, req)
	return rec
}

// call ส่ง request ตรวจเลขสถานะ แล้วคืน id จากคำตอบ (ถ้ามี)
func (room *testRoom) call(method, path string, body any, wantStatus int) int64 {
	room.t.Helper()
	rec := room.send(method, path, body)
	if rec.Code != wantStatus {
		room.t.Fatalf("%s %s: got %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body)
	}
	var res struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	return res.ID
}

func (room *testRoom) wantBalances(want ...balance) {
	room.t.Helper()
	var got []balance
	rec := room.send("GET", "/api/balances", nil)
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		room.t.Fatal(err)
	}
	gotSet, wantSet := map[balance]bool{}, map[balance]bool{}
	for _, b := range got {
		gotSet[b] = true
	}
	for _, b := range want {
		wantSet[b] = true
	}
	if fmt.Sprint(gotSet) != fmt.Sprint(wantSet) {
		room.t.Fatalf("ยอดค้าง: got %v, want %v", got, want)
	}
}

func TestSettlementFlow(t *testing.T) {
	room := newTestRoom(t)
	a, b, c := room.a, room.b, room.c

	room.call("POST", "/api/expenses", expenseRequest{"ข้าว", 5000, a, a, []int64{a, b, c}}, 201)
	room.wantBalances(balance{b, a, 1666}, balance{c, a, 1666})

	pay := settlementRequest{FromID: b, ToID: a, AmountSatang: 1666}
	room.call("POST", "/api/settlements", settlementRequest{b, a, 1000, 0}, 409) // ยอดไม่ตรง
	room.call("POST", "/api/settlements", settlementRequest{a, a, 1666, 0}, 400)
	room.call("POST", "/api/settlements", settlementRequest{a, b, 1666, 0}, 409) // กลับทิศ

	// รอยืนยัน: ยอดยังอยู่ และกดซ้ำไม่ได้
	id := room.call("POST", "/api/settlements", pay, 201)
	room.wantBalances(balance{b, a, 1666}, balance{c, a, 1666})
	room.call("POST", "/api/settlements", pay, 409)

	// ปฏิเสธ: จ่ายใหม่ได้
	room.call("POST", fmt.Sprintf("/api/settlements/%d/reject", id), map[string]int64{"memberId": a}, 200)
	room.wantBalances(balance{b, a, 1666}, balance{c, a, 1666})
	id = room.call("POST", "/api/settlements", pay, 201)

	// คนจ่ายยืนยันแทนคนรับไม่ได้
	confirm := fmt.Sprintf("/api/settlements/%d/confirm", id)
	room.call("POST", confirm, map[string]int64{"memberId": b}, 409)
	room.call("POST", confirm, map[string]int64{"memberId": a}, 200)
	room.wantBalances(balance{c, a, 1666})
	room.call("POST", confirm, map[string]int64{"memberId": a}, 409)
}

func TestConcurrentSettlements(t *testing.T) {
	room := newTestRoom(t)
	room.call("POST", "/api/expenses", expenseRequest{"ข้าว", 5000, room.a, room.a, []int64{room.a, room.b}}, 201)

	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Go(func() {
			codes[i] = room.send("POST", "/api/settlements", settlementRequest{room.b, room.a, 2500, 0}).Code
		})
	}
	wg.Wait()

	created := 0
	for _, code := range codes {
		if code == 201 {
			created++
		} else if code != 409 {
			t.Errorf("ได้สถานะ %d", code)
		}
	}
	if created != 1 {
		t.Errorf("สร้างได้ %d รายการ ต้องได้ 1", created)
	}
}

func TestEditAndDeleteExpense(t *testing.T) {
	room := newTestRoom(t)
	other := newTestRoom(t)
	a, b, c := room.a, room.b, room.c

	id := room.call("POST", "/api/expenses", expenseRequest{"ข้าว", 5000, a, a, []int64{a, b, c}}, 201)
	path := fmt.Sprintf("/api/expenses/%d", id)

	// A จ่ายแทน B กับ C โดยไม่ได้ร่วมหาร
	room.call("PUT", path, expenseRequest{"ขนม", 5001, a, a, []int64{b, c}}, 200)
	room.wantBalances(balance{b, a, 2500}, balance{c, a, 2500})

	var history historyResponse
	if err := json.Unmarshal(room.send("GET", "/api/history", nil).Body.Bytes(), &history); err != nil {
		t.Fatal(err)
	}
	if len(history.Expenses) != 1 || history.Expenses[0].Title != "ขนม" {
		t.Fatalf("ประวัติผิด: %+v", history)
	}
	for _, s := range history.Expenses[0].Shares {
		if s.Participating != (s.MemberID != a) {
			t.Errorf("participating ผิด: %+v", s)
		}
	}

	// ห้องอื่นแก้หรือลบไม่ได้
	other.call("PUT", path, expenseRequest{"x", 100, other.a, other.a, []int64{other.a}}, 404)
	other.call("DELETE", path, nil, 404)

	room.call("DELETE", path, nil, 200)
	room.wantBalances()
	room.call("DELETE", path, nil, 404)
	room.call("PUT", path, expenseRequest{"ขนม", 5001, a, a, []int64{b, c}}, 404)
}
