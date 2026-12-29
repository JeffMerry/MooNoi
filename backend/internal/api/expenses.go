package api

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"moonoi/internal/db"
	"moonoi/internal/money"
)

// expenseRequest ใช้ทั้งตอนเพิ่มและแก้รายการ
type expenseRequest struct {
	Title          string  `json:"title"`
	AmountSatang   int64   `json:"amountSatang"`
	PayerID        int64   `json:"payerId"`
	CreatedByID    int64   `json:"createdById"` // ใช้เฉพาะตอนเพิ่ม
	ParticipantIDs []int64 `json:"participantIds"`
}

// readExpense อ่าน ตรวจ และหารเงิน ถ้าไม่ผ่านจะตอบ error ให้แล้วคืน ok = false
func readExpense(w http.ResponseWriter, r *http.Request) (req expenseRequest, shares map[int64]int64, ok bool) {
	if !readJSON(w, r, &req) {
		return req, nil, false
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "ต้องใส่ชื่อรายการ")
		return req, nil, false
	}
	shares, err := money.Split(req.AmountSatang, req.PayerID, req.ParticipantIDs)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return req, nil, false
	}
	return req, shares, true
}

// people คือทุกคนที่เกี่ยวกับรายการนี้
func (req expenseRequest) people() []int64 {
	return append([]int64{req.PayerID, req.CreatedByID}, req.ParticipantIDs...)
}

func createShares(ctx context.Context, q *db.Queries, expenseID int64, req expenseRequest, shares map[int64]int64) error {
	for memberID, amount := range shares {
		err := q.CreateExpenseShare(ctx, db.CreateExpenseShareParams{
			ExpenseID:     expenseID,
			MemberID:      memberID,
			AmountSatang:  amount,
			Participating: slices.Contains(req.ParticipantIDs, memberID),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *server) createExpense(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	req, shares, ok := readExpense(w, r)
	if !ok {
		return
	}

	var notices []notice
	// บันทึกรายการกับส่วนหารใน transaction เดียวกัน
	done := s.change(w, r, http.StatusCreated, func(q *db.Queries) (any, error) {
		if err := checkMembers(ctx, q, roomID, req.people()...); err != nil {
			return nil, err
		}
		id, err := q.CreateExpense(ctx, db.CreateExpenseParams{
			RoomID:       roomID,
			Title:        req.Title,
			AmountSatang: req.AmountSatang,
			PayerID:      req.PayerID,
			CreatedByID:  req.CreatedByID,
		})
		if err != nil {
			return nil, err
		}
		if notices, err = newExpenseNotices(ctx, q, roomID, req, shares); err != nil {
			return nil, err
		}
		return idResponse{id}, createShares(ctx, q, id, req, shares)
	})
	if done {
		s.notify(roomID, notices)
	}
}

func (s *server) updateExpense(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, shares, ok := readExpense(w, r)
	if !ok {
		return
	}

	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		if err := checkExpenseUnlocked(ctx, q, id); err != nil {
			return nil, err
		}
		if err := checkMembers(ctx, q, roomID, req.people()...); err != nil {
			return nil, err
		}
		updated, err := q.UpdateExpense(ctx, db.UpdateExpenseParams{
			ID:           id,
			RoomID:       roomID,
			Title:        req.Title,
			AmountSatang: req.AmountSatang,
			PayerID:      req.PayerID,
		})
		if err != nil {
			return nil, err
		}
		if updated == 0 {
			return nil, errExpenseNotFound
		}
		// ลบส่วนหารเดิมแล้วใส่ชุดใหม่
		if err := q.DeleteExpenseShares(ctx, id); err != nil {
			return nil, err
		}
		return idResponse{id}, createShares(ctx, q, id, req, shares)
	})
}

func (s *server) deleteExpense(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		if err := checkExpenseUnlocked(ctx, q, id); err != nil {
			return nil, err
		}
		deleted, err := q.SoftDeleteExpense(ctx, db.SoftDeleteExpenseParams{ID: id, RoomID: roomIDFrom(r)})
		if err != nil {
			return nil, err
		}
		if deleted == 0 {
			return nil, errExpenseNotFound
		}
		return idResponse{id}, nil
	})
}

var errExpenseNotFound = userError{http.StatusNotFound, "ไม่พบรายการนี้ อาจถูกลบไปแล้ว"}

// checkExpenseUnlocked กันการแก้รายการที่มีคนออกจากห้องไปแล้ว
// เพราะยอดของเขาเคลียร์จบแล้ว ถ้าแก้จะกลับมาค้างโดยที่เจ้าตัวไม่อยู่
func checkExpenseUnlocked(ctx context.Context, q *db.Queries, expenseID int64) error {
	names, err := q.ListRemovedInExpense(ctx, expenseID)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return userError{http.StatusConflict,
			strings.Join(names, ", ") + " ออกจากห้องแล้ว ให้กลับเข้าห้องก่อนถึงจะแก้รายการนี้ได้"}
	}
	return nil
}
