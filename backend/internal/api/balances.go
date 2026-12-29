package api

import (
	"net/http"

	"moonoi/internal/db"
	"moonoi/internal/money"
)

// balance แปลว่า From ค้าง To อยู่ AmountSatang
type balance struct {
	FromID       int64 `json:"fromId"`
	ToID         int64 `json:"toId"`
	AmountSatang int64 `json:"amountSatang"`
}

func (s *server) listBalances(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	q := db.New(s.db)

	members, err := q.ListMembers(ctx, roomID)
	if err != nil {
		serverError(w, err)
		return
	}
	shareRows, err := q.ListExpenseShares(ctx, roomID)
	if err != nil {
		serverError(w, err)
		return
	}
	settlementRows, err := q.ListSettlements(ctx, roomID)
	if err != nil {
		serverError(w, err)
		return
	}

	expenses := toExpenses(shareRows)
	settlements := toSettlements(settlementRows)

	balances := []balance{}
	for i, a := range members {
		for _, b := range members[i+1:] {
			amount := money.Balance(a.ID, b.ID, expenses, settlements)
			switch {
			case amount > 0:
				balances = append(balances, balance{a.ID, b.ID, amount})
			case amount < 0:
				balances = append(balances, balance{b.ID, a.ID, -amount})
			}
		}
	}

	writeJSON(w, http.StatusOK, balances)
}

// toExpenses รวมแถวที่เป็นรายการเดียวกันให้เป็น Expense เดียว
// แถวต้องเรียงตาม ExpenseID มาแล้ว
func toExpenses(rows []db.ListExpenseSharesRow) []money.Expense {
	var expenses []money.Expense
	var lastID int64

	for _, row := range rows {
		if row.ExpenseID != lastID {
			expenses = append(expenses, money.Expense{
				PayerID: row.PayerID,
				Shares:  make(map[int64]int64),
			})
			lastID = row.ExpenseID
		}
		expenses[len(expenses)-1].Shares[row.MemberID] = row.AmountSatang
	}
	return expenses
}

func toSettlements(rows []db.ListSettlementsRow) []money.Settlement {
	var settlements []money.Settlement
	for _, row := range rows {
		settlements = append(settlements, money.Settlement{
			FromID: row.FromID,
			ToID:   row.ToID,
			Amount: row.AmountSatang,
			Status: money.Status(row.Status),
		})
	}
	return settlements
}
