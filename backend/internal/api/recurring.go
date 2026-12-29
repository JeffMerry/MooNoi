package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"moonoi/internal/db"
	"moonoi/internal/money"
	"moonoi/internal/recurring"
)

type recurringRequest struct {
	Title          string `json:"title"`
	AmountSatang   *int64 `json:"amountSatang"` // null = ยอดเปลี่ยนทุกเดือน ต้องกรอกเอง
	PayerID        int64  `json:"payerId"`
	DayOfMonth     int32  `json:"dayOfMonth"`
	StartNextMonth bool   `json:"startNextMonth"` // ใช้เฉพาะตอนเพิ่ม
}

type recurringItem struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	AmountSatang *int64 `json:"amountSatang"`
	PayerID      int64  `json:"payerId"`
	DayOfMonth   int32  `json:"dayOfMonth"`
	// เดือนที่ถึงกำหนดแล้วแต่ยังไม่ได้กรอกยอด เช่น "2026-12-01"
	MissingPeriods []string `json:"missingPeriods"`
}

type periodKey struct {
	recurringID int64
	period      time.Time
}

func recordedPeriods(ctx context.Context, q *db.Queries, roomID int64) (map[periodKey]bool, error) {
	rows, err := q.ListRecordedPeriods(ctx, roomID)
	if err != nil {
		return nil, err
	}
	recorded := make(map[periodKey]bool)
	for _, row := range rows {
		recorded[periodKey{row.RecurringID.Int64, row.Period.Time}] = true
	}
	return recorded, nil
}

// recordRecurring สร้างรายการของเดือนนั้น โดยหารครบทุกคนที่ยังอยู่ในห้อง
func recordRecurring(ctx context.Context, q *db.Queries, roomID int64, item db.ListRecurringRow, period time.Time, amount, createdByID int64) (expenseRequest, map[int64]int64, error) {
	req := expenseRequest{
		Title:        item.Title + " " + recurring.MonthName(period),
		AmountSatang: amount,
		PayerID:      item.PayerID,
		CreatedByID:  createdByID,
	}
	members, err := q.ListMembers(ctx, roomID)
	if err != nil {
		return req, nil, err
	}
	for _, m := range members {
		if !m.RemovedAt.Valid {
			req.ParticipantIDs = append(req.ParticipantIDs, m.ID)
		}
	}
	shares, err := money.Split(amount, item.PayerID, req.ParticipantIDs)
	if err != nil {
		return req, nil, err
	}
	expenseID, err := q.CreateExpenseFromRecurring(ctx, db.CreateExpenseFromRecurringParams{
		RoomID:       roomID,
		Title:        req.Title,
		AmountSatang: amount,
		PayerID:      item.PayerID,
		CreatedByID:  createdByID,
		RecurringID:  pgtype.Int8{Int64: item.ID, Valid: true},
		Period:       pgtype.Date{Time: period, Valid: true},
	})
	if err != nil {
		return req, nil, err
	}
	return req, shares, createShares(ctx, q, expenseID, req, shares)
}

// syncRecurring ถูกเรียกทุกครั้งที่เปิดแอป
func (s *server) syncRecurring(w http.ResponseWriter, r *http.Request) {
	// change ล็อกห้องให้ ถ้าเปิดแอปพร้อมกันหลายเครื่องจะทำทีละเครื่อง
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		return s.syncRoom(r.Context(), q, roomIDFrom(r))
	})
}

// syncRoom บันทึกค่าประจำยอดคงที่ที่ถึงกำหนด ต้องล็อกห้องไว้ก่อนเรียก
// แล้วคืนค่าประจำทั้งหมด พร้อมเดือนที่ยังรอกรอกยอด
func (s *server) syncRoom(ctx context.Context, q *db.Queries, roomID int64) ([]recurringItem, error) {
	rows, err := q.ListRecurring(ctx, roomID)
	if err != nil {
		return nil, err
	}
	recorded, err := recordedPeriods(ctx, q, roomID)
	if err != nil {
		return nil, err
	}

	items := []recurringItem{}
	for _, row := range rows {
		item := recurringItem{
			ID:             row.ID,
			Title:          row.Title,
			PayerID:        row.PayerID,
			DayOfMonth:     row.DayOfMonth,
			MissingPeriods: []string{},
		}
		if row.AmountSatang.Valid {
			item.AmountSatang = &row.AmountSatang.Int64
		}
		for _, period := range recurring.DuePeriods(row.StartPeriod.Time, int(row.DayOfMonth), s.now()) {
			if recorded[periodKey{row.ID, period}] {
				continue
			}
			if item.AmountSatang == nil {
				item.MissingPeriods = append(item.MissingPeriods, period.Format(time.DateOnly))
				continue
			}
			if _, _, err := recordRecurring(ctx, q, roomID, row, period, *item.AmountSatang, row.PayerID); err != nil {
				return nil, err
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// recordRecurringAmount คือการกรอกยอดค่าน้ำ/ค่าไฟของเดือนที่ถึงกำหนด
func (s *server) recordRecurringAmount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req struct {
		Period       string `json:"period"`
		AmountSatang int64  `json:"amountSatang"`
		CreatedByID  int64  `json:"createdById"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.AmountSatang <= 0 {
		writeError(w, http.StatusBadRequest, money.ErrInvalidAmount.Error())
		return
	}

	var notices []notice
	done := s.change(w, r, http.StatusCreated, func(q *db.Queries) (any, error) {
		if err := checkMembers(ctx, q, roomID, req.CreatedByID); err != nil {
			return nil, err
		}
		rows, err := q.ListRecurring(ctx, roomID)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(rows, func(row db.ListRecurringRow) bool { return row.ID == id })
		if i < 0 {
			return nil, errRecurringNotFound
		}
		item := rows[i]

		due := recurring.DuePeriods(item.StartPeriod.Time, int(item.DayOfMonth), s.now())
		j := slices.IndexFunc(due, func(p time.Time) bool { return p.Format(time.DateOnly) == req.Period })
		if j < 0 {
			return nil, userError{http.StatusBadRequest, "เดือนนี้ยังไม่ถึงกำหนด"}
		}
		recorded, err := recordedPeriods(ctx, q, roomID)
		if err != nil {
			return nil, err
		}
		if recorded[periodKey{id, due[j]}] {
			return nil, userError{http.StatusConflict, "มีคนกรอกยอดของเดือนนี้แล้ว"}
		}
		expense, shares, err := recordRecurring(ctx, q, roomID, item, due[j], req.AmountSatang, req.CreatedByID)
		if err != nil {
			return nil, err
		}
		notices, err = newExpenseNotices(ctx, q, roomID, expense, shares)
		return idResponse{id}, err
	})
	if done {
		s.notify(roomID, notices)
	}
}

func readRecurring(w http.ResponseWriter, r *http.Request) (req recurringRequest, amount pgtype.Int8, ok bool) {
	if !readJSON(w, r, &req) {
		return req, amount, false
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "ต้องใส่ชื่อรายการ")
		return req, amount, false
	}
	if req.DayOfMonth < 1 || req.DayOfMonth > 31 {
		writeError(w, http.StatusBadRequest, "วันที่ต้องอยู่ระหว่าง 1 ถึง 31")
		return req, amount, false
	}
	if req.AmountSatang != nil {
		if *req.AmountSatang <= 0 {
			writeError(w, http.StatusBadRequest, money.ErrInvalidAmount.Error())
			return req, amount, false
		}
		amount = pgtype.Int8{Int64: *req.AmountSatang, Valid: true}
	}
	return req, amount, true
}

func (s *server) createRecurring(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	req, amount, ok := readRecurring(w, r)
	if !ok {
		return
	}
	start := recurring.Period(s.now())
	if req.StartNextMonth {
		start = start.AddDate(0, 1, 0)
	}
	s.change(w, r, http.StatusCreated, func(q *db.Queries) (any, error) {
		if err := checkMembers(ctx, q, roomID, req.PayerID); err != nil {
			return nil, err
		}
		id, err := q.CreateRecurring(ctx, db.CreateRecurringParams{
			RoomID:       roomID,
			Title:        req.Title,
			AmountSatang: amount,
			PayerID:      req.PayerID,
			DayOfMonth:   req.DayOfMonth,
			StartPeriod:  pgtype.Date{Time: start, Valid: true},
		})
		return idResponse{id}, err
	})
}

var errRecurringNotFound = userError{http.StatusNotFound, "ไม่พบค่าประจำนี้ อาจถูกเลิกใช้ไปแล้ว"}

// updateRecurring มีผลกับเดือนที่ยังไม่ได้บันทึกเท่านั้น รายการเก่าไม่เปลี่ยน
func (s *server) updateRecurring(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	req, amount, ok := readRecurring(w, r)
	if !ok {
		return
	}
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		if err := checkMembers(ctx, q, roomID, req.PayerID); err != nil {
			return nil, err
		}
		updated, err := q.UpdateRecurring(ctx, db.UpdateRecurringParams{
			ID:           id,
			RoomID:       roomID,
			Title:        req.Title,
			AmountSatang: amount,
			PayerID:      req.PayerID,
			DayOfMonth:   req.DayOfMonth,
		})
		if err == nil && updated == 0 {
			err = errRecurringNotFound
		}
		return idResponse{id}, err
	})
}

func (s *server) deactivateRecurring(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		updated, err := q.DeactivateRecurring(r.Context(), db.DeactivateRecurringParams{
			ID:     id,
			RoomID: roomIDFrom(r),
		})
		if err == nil && updated == 0 {
			err = errRecurringNotFound
		}
		return idResponse{id}, err
	})
}
