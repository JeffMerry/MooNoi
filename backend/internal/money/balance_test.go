package money

import "testing"

func TestBalanceNetsWithinPair(t *testing.T) {
	expenses := []Expense{
		{PayerID: 2, Shares: map[int64]int64{1: 10000, 2: 10000}},
		{PayerID: 1, Shares: map[int64]int64{1: 3000, 2: 3000}},
	}

	got := Balance(1, 2, expenses, nil)
	want := int64(7000)

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestBalancePendingThenConfirmed(t *testing.T) {
	expenses := []Expense{
		{PayerID: 2, Shares: map[int64]int64{1: 10000, 2: 10000}},
	}
	settlements := []Settlement{
		{FromID: 1, ToID: 2, Amount: 10000, Status: StatusPending},
	}

	if got := Balance(1, 2, expenses, settlements); got != 10000 {
		t.Errorf("รอการยืนยัน: got %d, want 10000", got)
	}

	settlements[0].Status = StatusConfirmed

	if got := Balance(1, 2, expenses, settlements); got != 0 {
		t.Errorf("ยืนยันเเล้ว: got %d, want 0", got)
	}
}
