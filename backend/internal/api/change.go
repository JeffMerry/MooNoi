package api

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"moonoi/internal/db"
)

type idResponse struct {
	ID int64 `json:"id"`
}

// userError คือ error ที่บอกผู้ใช้ได้ พร้อมเลขสถานะ
type userError struct {
	status  int
	message string
}

func (e userError) Error() string { return e.message }

// writeFailure ถ้าเป็น userError บอกข้อความนั้น ถ้าไม่ใช่ถือว่าระบบมีปัญหา
func writeFailure(w http.ResponseWriter, err error) {
	if ue, ok := errors.AsType[userError](err); ok {
		writeError(w, ue.status, ue.message)
		return
	}
	serverError(w, err)
}

// change ทำงานใน transaction เดียวโดยล็อกห้องไว้ก่อน คนในห้องเดียวกันจึงแก้ข้อมูลทีละคน
// ถ้า fn คืน error จะยกเลิกทุกอย่างที่ทำไป คืน true เมื่อบันทึกสำเร็จ
func (s *server) change(w http.ResponseWriter, r *http.Request, status int, fn func(q *db.Queries) (any, error)) bool {
	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		serverError(w, err)
		return false
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)

	if _, err := q.LockRoom(ctx, roomIDFrom(r)); err != nil {
		serverError(w, err)
		return false
	}
	data, err := fn(q)
	if err != nil {
		writeFailure(w, err)
		return false
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, err)
		return false
	}
	writeJSON(w, status, data)
	return true
}

// checkMembers ทุกคนต้องอยู่ในห้องนี้และยังไม่ออกไป
func checkMembers(ctx context.Context, q *db.Queries, roomID int64, ids ...int64) error {
	slices.Sort(ids)
	ids = slices.Compact(ids)
	count, err := q.CountActiveMembers(ctx, db.CountActiveMembersParams{RoomID: roomID, MemberIds: ids})
	if err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return userError{http.StatusBadRequest, "มีคนที่ไม่ได้อยู่ในห้องนี้"}
	}
	return nil
}
