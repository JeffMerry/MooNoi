package api

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

func (room *testRoom) history() historyResponse {
	room.t.Helper()
	var h historyResponse
	if err := json.Unmarshal(room.send("GET", "/api/history", nil).Body.Bytes(), &h); err != nil {
		room.t.Fatal(err)
	}
	return h
}

// wantShare ตรวจสถานะการจ่ายของส่วนหารหนึ่งส่วน
func (room *testRoom) wantShare(expenseID, memberID int64, payment string, payable bool) {
	room.t.Helper()
	for _, e := range room.history().Expenses {
		for _, s := range e.Shares {
			if e.ID == expenseID && s.MemberID == memberID {
				if s.Payment != payment || s.Payable != payable {
					room.t.Fatalf("got %s payable=%v, want %s payable=%v", s.Payment, s.Payable, payment, payable)
				}
				return
			}
		}
	}
	room.t.Fatalf("ไม่พบส่วนของ %d ในรายการ %d", memberID, expenseID)
}

func (room *testRoom) expense(title string, amount, payer int64, people ...int64) int64 {
	room.t.Helper()
	return room.call("POST", "/api/expenses", expenseRequest{title, amount, payer, payer, people}, 201)
}

func (room *testRoom) decide(id int64, what string, by int64) {
	room.t.Helper()
	room.call("POST", fmt.Sprintf("/api/settlements/%d/%s", id, what), map[string]int64{"memberId": by}, 200)
}

func TestPayOneExpense(t *testing.T) {
	room := newTestRoom(t)
	a, b, c := room.a, room.b, room.c
	rice := room.expense("ข้าว", 2400, a, a, b)
	ice := room.expense("น้ำแข็ง", 1600, a, a, b)
	room.wantShare(rice, a, "", false) // คนออกเงินไม่ต้องคืนใคร
	room.wantShare(rice, b, "UNPAID", true)

	pay := func(from, to, amount, expense int64, want int) int64 {
		t.Helper()
		return room.call("POST", "/api/settlements", settlementRequest{from, to, amount, expense}, want)
	}
	pay(b, a, 1000, rice, 409) // ยอดไม่ตรง
	pay(c, a, 1200, rice, 409) // ไม่ได้ร่วมหาร
	pay(a, b, 1200, rice, 409) // กลับทิศ

	id := pay(b, a, 1200, rice, 201)
	room.wantShare(rice, b, "PENDING", false)
	room.wantShare(ice, b, "UNPAID", false) // รอยืนยันได้ทีละครั้งต่อคู่
	pay(b, a, 800, ice, 409)
	pay(b, a, 2000, 0, 409)
	room.wantBalances(balance{b, a, 2000})

	room.decide(id, "reject", a)
	room.wantShare(rice, b, "UNPAID", true)

	room.decide(pay(b, a, 1200, rice, 201), "confirm", a)
	room.wantShare(rice, b, "PAID", false)
	room.wantShare(ice, b, "UNPAID", true)
	room.wantBalances(balance{b, a, 800})
	pay(b, a, 1200, rice, 409) // จ่ายรายการเดิมซ้ำไม่ได้

	last := room.history().Settlements[1]
	if !slices.Equal(last.ExpenseIDs, []int64{rice}) {
		t.Errorf("การโอนต้องจ่ายรายการข้าว: %v", last.ExpenseIDs)
	}

	// แก้ราคาหลังจ่ายแล้ว ส่วนต่างกลับมาอยู่ในยอดรวม
	room.call("PUT", fmt.Sprintf("/api/expenses/%d", rice), expenseRequest{"ข้าว", 3000, a, a, []int64{a, b}}, 200)
	room.wantBalances(balance{b, a, 1100})

	// จ่ายเต็มยอด ทุกรายการที่เหลือถือว่าจ่ายแล้ว
	room.decide(pay(b, a, 1100, 0, 201), "confirm", a)
	room.wantShare(ice, b, "PAID", false)
	room.wantBalances()
}

func TestPayOneExpenseWithNetting(t *testing.T) {
	room := newTestRoom(t)
	a, b := room.a, room.b
	big := room.expense("ชาบู", 4000, a, a, b)     // b ค้าง 2000
	small := room.expense("น้ำ", 600, a, a, b)     // b ค้าง 300
	back := room.expense("แท็กซี่", 3400, b, a, b) // a ค้าง 1700
	room.wantBalances(balance{b, a, 600})

	room.wantShare(big, b, "UNPAID", false) // เกินยอดสุทธิ จ่ายแยกไม่ได้
	room.wantShare(small, b, "UNPAID", true)
	room.wantShare(back, a, "UNPAID", false) // ฝั่งนี้ไม่ได้ค้างสุทธิ
	room.call("POST", "/api/settlements", settlementRequest{b, a, 2000, big}, 409)
	room.call("POST", "/api/settlements", settlementRequest{a, b, 1700, back}, 409)

	id := room.call("POST", "/api/settlements", settlementRequest{b, a, 300, small}, 201)
	room.decide(id, "confirm", a)
	room.wantBalances(balance{b, a, 300})

	// เคลียร์หมด รายการทั้งสองทิศจบไปด้วยกัน
	id = room.call("POST", "/api/settlements", settlementRequest{b, a, 300, 0}, 201)
	room.decide(id, "confirm", a)
	room.wantShare(big, b, "PAID", false)
	room.wantShare(back, a, "PAID", false)
}

func TestPaidExpenseChangesPayer(t *testing.T) {
	room := newTestRoom(t)
	a, b, c := room.a, room.b, room.c
	id := room.expense("ข้าว", 3000, a, a, b, c)
	room.decide(room.call("POST", "/api/settlements", settlementRequest{b, a, 1000, id}, 201), "confirm", a)

	// จริงๆ c เป็นคนออกเงิน b จึงต้องคืน c และได้เงินคืนจาก a
	room.call("PUT", fmt.Sprintf("/api/expenses/%d", id), expenseRequest{"ข้าว", 3000, c, a, []int64{a, b, c}}, 200)
	room.wantShare(id, b, "UNPAID", true)
	room.wantBalances(balance{a, b, 1000}, balance{a, c, 1000}, balance{b, c, 1000})
}
