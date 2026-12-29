package api

import (
	"net/http"
	"time"

	"moonoi/internal/db"
)

type historyShare struct {
	MemberID      int64 `json:"memberId"`
	AmountSatang  int64 `json:"amountSatang"`
	Participating bool  `json:"participating"`
}

type historyExpense struct {
	ID           int64          `json:"id"`
	Title        string         `json:"title"`
	AmountSatang int64          `json:"amountSatang"`
	PayerID      int64          `json:"payerId"`
	CreatedAt    time.Time      `json:"createdAt"`
	Shares       []historyShare `json:"shares"`
}

type historySettlement struct {
	ID           int64     `json:"id"`
	FromID       int64     `json:"fromId"`
	ToID         int64     `json:"toId"`
	AmountSatang int64     `json:"amountSatang"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"createdAt"`
}

type historyResponse struct {
	Expenses    []historyExpense    `json:"expenses"`
	Settlements []historySettlement `json:"settlements"`
}

func (s *server) listHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	q := db.New(s.db)

	expenseRows, err := q.ListExpenses(ctx, roomID)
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

	shares := make(map[int64][]historyShare)
	for _, row := range shareRows {
		shares[row.ExpenseID] = append(shares[row.ExpenseID], historyShare{
			MemberID:      row.MemberID,
			AmountSatang:  row.AmountSatang,
			Participating: row.Participating,
		})
	}

	res := historyResponse{Expenses: []historyExpense{}, Settlements: []historySettlement{}}
	for _, row := range expenseRows {
		if shares[row.ID] == nil {
			continue // ถูกลบระหว่างสอง query
		}
		res.Expenses = append(res.Expenses, historyExpense{
			ID:           row.ID,
			Title:        row.Title,
			AmountSatang: row.AmountSatang,
			PayerID:      row.PayerID,
			CreatedAt:    row.CreatedAt.Time,
			Shares:       shares[row.ID],
		})
	}
	for _, row := range settlementRows {
		res.Settlements = append(res.Settlements, historySettlement{
			ID:           row.ID,
			FromID:       row.FromID,
			ToID:         row.ToID,
			AmountSatang: row.AmountSatang,
			Status:       row.Status,
			CreatedAt:    row.CreatedAt.Time,
		})
	}
	writeJSON(w, http.StatusOK, res)
}
