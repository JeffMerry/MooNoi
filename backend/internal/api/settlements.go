package api

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"moonoi/internal/db"
	"moonoi/internal/money"
)

type settlementRequest struct {
	FromID       int64 `json:"fromId"`
	ToID         int64 `json:"toId"`
	AmountSatang int64 `json:"amountSatang"` // ยอดที่คนจ่ายเห็นบนจอตอนกด
	ExpenseID    int64 `json:"expenseId"`    // จ่ายเฉพาะรายการนี้ ถ้าไม่ส่งมาคือจ่ายเต็มยอดค้าง
}

var errAmountChanged = userError{http.StatusConflict, "ยอดเพิ่งเปลี่ยน ตรวจยอดใหม่แล้วกดอีกครั้ง"}

// createSettlement คือปุ่ม "จ่ายแล้ว" ทั้งแบบเต็มยอดค้างของคู่นั้น และแบบทีละรายการ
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

	// change ล็อกห้องให้ ยอดจึงไม่เปลี่ยนระหว่างที่เราคำนวณกับบันทึก
	var notices []notice
	done := s.change(w, r, http.StatusCreated, func(q *db.Queries) (any, error) {
		l, err := loadLedger(ctx, q, roomID)
		if err != nil {
			return nil, err
		}
		if l.hasPending(req.FromID, req.ToID) {
			return nil, userError{http.StatusConflict, "มีการจ่ายที่รอยืนยันอยู่แล้ว"}
		}

		total := l.balance(req.FromID, req.ToID)
		amount := total
		if req.ExpenseID != 0 {
			if amount, err = l.itemAmount(req); err != nil {
				return nil, err
			}
		}
		if amount <= 0 || amount != req.AmountSatang {
			return nil, errAmountChanged
		}

		expenseIDs := []int64{req.ExpenseID}
		if amount == total { // เคลียร์หมด ทุกรายการของคู่นี้จึงจบไปด้วย
			expenseIDs = l.unpaidBetween(req.FromID, req.ToID)
		}

		if notices, err = settlementNotice(ctx, q, roomID, req, expenseIDs); err != nil {
			return nil, err
		}
		id, err := q.CreateSettlement(ctx, db.CreateSettlementParams{
			RoomID:       roomID,
			FromID:       req.FromID,
			ToID:         req.ToID,
			AmountSatang: amount,
		})
		if err != nil {
			return nil, err
		}
		return idResponse{id}, q.LinkSettlementExpenses(ctx, db.LinkSettlementExpensesParams{
			SettlementID: id,
			ExpenseIds:   expenseIDs,
		})
	})
	if done {
		s.notify(roomID, notices)
	}
}

// itemAmount คืนส่วนที่คนจ่ายต้องคืนในรายการเดียว ถ้าจ่ายแยกไม่ได้จะบอกสาเหตุ
func (l *ledger) itemAmount(req settlementRequest) (int64, error) {
	for _, share := range l.shares {
		if share.ExpenseID != req.ExpenseID || share.MemberID != req.FromID || share.PayerID != req.ToID {
			continue
		}
		if l.state(share) != shareUnpaid {
			return 0, userError{http.StatusConflict, "รายการนี้จ่ายไปแล้ว"}
		}
		if !l.payable(share) {
			return 0, userError{http.StatusConflict,
				"ยอดค้างเหลือน้อยกว่ารายการนี้ ให้จ่ายยอดรวมจากหน้าหลักแทน"}
		}
		return share.AmountSatang, nil
	}
	return 0, errAmountChanged // ถูกลบหรือแก้คนจ่ายไปแล้ว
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

		var notices []notice
		done := s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
			// SQL เช็กให้ด้วยว่าเป็นคนรับ และยังรอยืนยันอยู่
			decided, err := q.DecideSettlement(ctx, db.DecideSettlementParams{
				ID:     id,
				RoomID: roomID,
				ToID:   req.MemberID,
				Status: string(status),
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, userError{http.StatusConflict, "ยืนยันไม่ได้ รายการนี้อาจถูกตอบไปแล้ว"}
			}
			if err != nil {
				return nil, err
			}
			names, err := memberNames(ctx, q, roomID)
			if err != nil {
				return nil, err
			}
			text := names[req.MemberID] + " ได้รับเงิน " + money.Baht(decided.AmountSatang) + " บาทแล้ว"
			if status == money.StatusRejected {
				text = names[req.MemberID] + " ยังไม่ได้รับเงิน " + money.Baht(decided.AmountSatang) + " บาท ลองเช็กอีกครั้ง"
			}
			notices = []notice{{decided.FromID, text}}
			return idResponse{id}, nil
		})
		if done {
			s.notify(roomID, notices)
		}
	}
}
