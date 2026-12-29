package api

import (
	"context"

	"moonoi/internal/db"
	"moonoi/internal/money"
)

// สถานะของส่วนหาร ว่าเจ้าของส่วนจ่ายคืนคนออกเงินหรือยัง
const (
	shareUnpaid  = "UNPAID"
	sharePending = "PENDING"
	sharePaid    = "PAID"
)

// ledger คือข้อมูลเงินทั้งหมดของห้อง ใช้ตอบว่าใครค้างใคร และรายการไหนจ่ายแล้ว
type ledger struct {
	shares      []db.ListExpenseSharesRow
	settlements []db.ListSettlementsRow
	expenseIDs  map[int64][]int64 // รหัสการโอน -> รายการที่จ่าย

	paidBy   map[int64][]db.ListSettlementsRow // รหัสรายการ -> การโอนที่จ่ายรายการนั้น
	balances map[[2]int64]int64                // จำยอดที่คิดแล้ว ไม่ต้องคิดซ้ำทุกรายการ
}

func loadLedger(ctx context.Context, q *db.Queries, roomID int64) (*ledger, error) {
	shares, err := q.ListExpenseShares(ctx, roomID)
	if err != nil {
		return nil, err
	}
	settlements, err := q.ListSettlements(ctx, roomID)
	if err != nil {
		return nil, err
	}
	links, err := q.ListSettlementExpenses(ctx, roomID)
	if err != nil {
		return nil, err
	}

	l := &ledger{
		shares:      shares,
		settlements: settlements,
		expenseIDs:  make(map[int64][]int64),
		paidBy:      make(map[int64][]db.ListSettlementsRow),
		balances:    make(map[[2]int64]int64),
	}
	byID := make(map[int64]db.ListSettlementsRow)
	for _, row := range settlements {
		byID[row.ID] = row
	}
	for _, link := range links {
		l.expenseIDs[link.SettlementID] = append(l.expenseIDs[link.SettlementID], link.ExpenseID)
		// การโอนที่เพิ่งเกิดระหว่างสอง query จะยังไม่อยู่ใน byID ข้ามไปก่อน
		if row, ok := byID[link.SettlementID]; ok {
			l.paidBy[link.ExpenseID] = append(l.paidBy[link.ExpenseID], row)
		}
	}
	return l, nil
}

// balance คืนยอดที่ from ค้าง to หลังหักลบกันแล้ว
func (l *ledger) balance(from, to int64) int64 {
	key := [2]int64{from, to}
	amount, ok := l.balances[key]
	if !ok {
		amount = money.Balance(from, to, toExpenses(l.shares), toSettlements(l.settlements))
		l.balances[key] = amount
	}
	return amount
}

func (l *ledger) hasPending(a, b int64) bool {
	for _, row := range l.settlements {
		if samePair(row, a, b) && money.Status(row.Status) == money.StatusPending {
			return true
		}
	}
	return false
}

func samePair(row db.ListSettlementsRow, a, b int64) bool {
	return row.FromID == a && row.ToID == b || row.FromID == b && row.ToID == a
}

// state บอกสถานะของส่วนหาร คืนค่าว่างถ้าเป็นส่วนของคนออกเงินเอง
func (l *ledger) state(share db.ListExpenseSharesRow) string {
	if share.MemberID == share.PayerID || share.AmountSatang == 0 {
		return ""
	}
	state := shareUnpaid
	for _, row := range l.paidBy[share.ExpenseID] {
		// ถ้าแก้คนจ่ายทีหลัง การโอนเดิมเป็นของคู่อื่น ไม่นับ
		if !samePair(row, share.MemberID, share.PayerID) {
			continue
		}
		switch money.Status(row.Status) {
		case money.StatusConfirmed:
			return sharePaid
		case money.StatusPending:
			state = sharePending
		}
	}
	return state
}

// payable บอกว่าจ่ายแยกเฉพาะรายการนี้ได้ไหม
// ต้องไม่เกินยอดค้างสุทธิ ไม่อย่างนั้นจะจ่ายเกินเมื่ออีกฝ่ายก็ค้างเราอยู่
func (l *ledger) payable(share db.ListExpenseSharesRow) bool {
	return l.state(share) == shareUnpaid &&
		!l.hasPending(share.MemberID, share.PayerID) &&
		share.AmountSatang <= l.balance(share.MemberID, share.PayerID)
}

// unpaidBetween คืนรายการที่ยังไม่ได้จ่ายของคู่นี้ ทั้งสองทิศ
func (l *ledger) unpaidBetween(a, b int64) []int64 {
	var ids []int64
	for _, share := range l.shares {
		inPair := share.PayerID == a && share.MemberID == b || share.PayerID == b && share.MemberID == a
		if inPair && l.state(share) == shareUnpaid {
			ids = append(ids, share.ExpenseID)
		}
	}
	return ids
}
