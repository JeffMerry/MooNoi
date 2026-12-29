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
func recordRecurring(ctx context.Context, q *db.Queries, roomID int64, item db.ListRecurringRow, period time.Time, amount, createdByID int64) error {
	members, err := q.ListMembers(ctx, roomID)
	if err != nil {
		return err
	}
	var ids []int64
	for _, m := range members {
		if !m.RemovedAt.Valid {
			ids = append(ids, m.ID)
		}
	}
	shares, err := money.Split(amount, item.PayerID, ids)
	if err != nil {
		return err
	}
	expenseID, err := q.CreateExpenseFromRecurring(ctx, db.CreateExpenseFromRecurringParams{
		RoomID:       roomID,
		Title:        item.Title + " " + recurring.MonthName(period),
		AmountSatang: amount,
		PayerID:      item.PayerID,
		CreatedByID:  createdByID,
		RecurringID:  pgtype.Int8{Int64: item.ID, Valid: true},
		Period:       pgtype.Date{Time: period, Valid: true},
	})
	if err != nil {
		return err
	}
	return createShares(ctx, q, expenseID, expenseRequest{ParticipantIDs: ids}, shares)
}

// syncRecurring ถูกเรียกทุกครั้งที่เปิดแอป บันทึกค่าประจำยอดคงที่ที่ถึงกำหนด
// แล้วคืนค่าประจำทั้งหมด พร้อมเดือนที่ยังรอกรอกยอด
func (s *server) syncRecurring(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)

	tx, err := s.db.Begin(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)

	// ล็อกห้อง ถ้าเปิดแอปพร้อมกันหลายเครื่องจะทำทีละเครื่อง
	if _, err := q.LockRoom(ctx, roomID); err != nil {
		serverError(w, err)
		return
	}
	rows, err := q.ListRecurring(ctx, roomID)
	if err != nil {
		serverError(w, err)
		return
	}
	recorded, err := recordedPeriods(ctx, q, roomID)
	if err != nil {
		serverError(w, err)
		return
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
			if err := recordRecurring(ctx, q, roomID, row, period, *item.AmountSatang, row.PayerID); err != nil {
				serverError(w, err)
				return
			}
		}
		items = append(items, item)
	}

	if err := tx.Commit(ctx); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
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
	if err := checkMembers(ctx, q, roomID, req.CreatedByID); err != nil {
		writeFailure(w, err)
		return
	}
	rows, err := q.ListRecurring(ctx, roomID)
	if err != nil {
		serverError(w, err)
		return
	}
	i := slices.IndexFunc(rows, func(row db.ListRecurringRow) bool { return row.ID == id })
	if i < 0 {
		writeError(w, http.StatusNotFound, "ไม่พบค่าประจำนี้ อาจถูกเลิกใช้ไปแล้ว")
		return
	}
	item := rows[i]

	due := recurring.DuePeriods(item.StartPeriod.Time, int(item.DayOfMonth), s.now())
	j := slices.IndexFunc(due, func(p time.Time) bool { return p.Format(time.DateOnly) == req.Period })
	if j < 0 {
		writeError(w, http.StatusBadRequest, "เดือนนี้ยังไม่ถึงกำหนด")
		return
	}
	recorded, err := recordedPeriods(ctx, q, roomID)
	if err != nil {
		serverError(w, err)
		return
	}
	if recorded[periodKey{id, due[j]}] {
		writeError(w, http.StatusConflict, "มีคนกรอกยอดของเดือนนี้แล้ว")
		return
	}

	if err := recordRecurring(ctx, q, roomID, item, due[j], req.AmountSatang, req.CreatedByID); err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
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
