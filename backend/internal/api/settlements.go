package api

import (
	"net/http"

	"moonoi/internal/db"
	"moonoi/internal/money"
)

type settlementRequest struct {
	FromID       int64 `json:"fromId"`
	ToID         int64 `json:"toId"`
	AmountSatang int64 `json:"amountSatang"` // ยอดที่คนจ่ายเห็นบนจอตอนกด
}

// createSettlement คือปุ่ม "จ่ายแล้ว" จ่ายเต็มยอดค้างของคู่นั้นเสมอ
func (s *server) createSettlement(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)

	var req settlementRequest
	if !readJSON(w, r, &req) {
		return
	}
	if req.FromID == req.ToID {
		writeError(w, http.StatusBadRequest, "จ่ายให้ตัวเองไม่ได้")
		return
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)

	// ล็อกห้อง เพื่อไม่ให้ยอดเปลี่ยนระหว่างที่เราคำนวณกับบันทึก
	if _, err := q.LockRoom(ctx, roomID); err != nil {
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

	for _, row := range settlementRows {
		samePair := row.FromID == req.FromID && row.ToID == req.ToID ||
			row.FromID == req.ToID && row.ToID == req.FromID
		if samePair && money.Status(row.Status) == money.StatusPending {
			writeError(w, http.StatusConflict, "มีการจ่ายที่รอยืนยันอยู่แล้ว")
			return
		}
	}

	amount := money.Balance(req.FromID, req.ToID, toExpenses(shareRows), toSettlements(settlementRows))
	if amount <= 0 || amount != req.AmountSatang {
		writeError(w, http.StatusConflict, "ยอดเพิ่งเปลี่ยน ตรวจยอดใหม่แล้วกดอีกครั้ง")
		return
	}

	id, err := q.CreateSettlement(ctx, db.CreateSettlementParams{
		RoomID:       roomID,
		FromID:       req.FromID,
		ToID:         req.ToID,
		AmountSatang: amount,
	})
	if err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// decideSettlement สร้าง handler ของปุ่ม "ได้รับแล้ว" หรือ "ยังไม่ได้รับ"
func (s *server) decideSettlement(status money.Status) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		roomID := roomIDFrom(r)
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		var req struct {
			MemberID int64 `json:"memberId"`
		}
		if !readJSON(w, r, &req) {
			return
		}

		tx, err := s.db.Begin(ctx)
		if err != nil {
			serverError(w, err)
			return
		}
		defer tx.Rollback(ctx)
		q := db.New(tx)

		if _, err := q.LockRoom(ctx, roomID); err != nil {
			serverError(w, err)
			return
		}
		// SQL เช็กให้ด้วยว่าเป็นคนรับ และยังรอยืนยันอยู่
		decided, err := q.DecideSettlement(ctx, db.DecideSettlementParams{
			ID:     id,
			RoomID: roomID,
			ToID:   req.MemberID,
			Status: string(status),
		})
		if err != nil {
			serverError(w, err)
			return
		}
		if decided == 0 {
			writeError(w, http.StatusConflict, "ยืนยันไม่ได้ รายการนี้อาจถูกตอบไปแล้ว")
			return
		}
		if err := tx.Commit(ctx); err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]int64{"id": id})
	}
}
