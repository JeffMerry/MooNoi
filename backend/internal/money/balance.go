package money

//Expense คือรายการค่าใช้จ่ายหนึ่งรายการที่หารเเล้ว
type Expense struct {
	PayerID int64
	Shares  map[int64]int64 //รหัสคน -> ส่วนของคนนั้น
}

//  Status สภานะของการโอนเงิน
type Status string

const (
	StatusPending   Status = "PENDING"
	StatusConfirmed Status = "CONFIRMED"
	StatusRejected  Status = "REJECTED"
)

// Settlement การโอนเงินหนึ่งครั้ง
type Settlement struct {
	FromID int64
	ToID   int64
	Amount int64
	Status Status
}

// Balance คืนยอดที่ a ค้าง b
// ถ้าติดลบ เเปลว่า b ค้าง a
func Balance(a, b int64, expenses []Expense, settlements []Settlement) int64 {
	var total int64

	for _, e := range expenses {
		switch e.PayerID {
		case b:
			total += e.Shares[a]
		case a:
			total -= e.Shares[b]
		}
	}

	for _, s := range settlements {
		if s.Status != StatusConfirmed {
			continue
		}
		switch {
		case s.FromID == a && s.ToID == b:
			total -= s.Amount
		case s.FromID == b && s.ToID == a:
			total += s.Amount
		}
	}

	return total
}
