package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"

	"moonoi/internal/db"
	"moonoi/internal/money"
)

const maxMembers = 20

type member struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Removed bool   `json:"removed"` // ออกจากห้องแล้ว เก็บไว้ให้ประวัติมีชื่อ
}

func readMemberName(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return "", false
	}
	return cleanName(w, req.Name, "ชื่อเล่น")
}

// nameTaken แปลง error ของ UNIQUE (ชื่อซ้ำในห้อง) เป็นข้อความที่อ่านเข้าใจ
func nameTaken(err error) error {
	// 23505 คือรหัส error ของ PostgreSQL เมื่อค่าซ้ำกับ UNIQUE
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return userError{http.StatusConflict, "มีหรือเคยมีชื่อนี้ในห้องแล้ว ใช้ชื่ออื่น"}
	}
	return err
}

// findMember หาสมาชิกในห้องนี้ ทั้งที่อยู่และที่ออกไปแล้ว พร้อมจำนวนคนที่ยังอยู่
func findMember(ctx context.Context, q *db.Queries, roomID, id int64) (found db.ListMembersRow, active int, err error) {
	rows, err := q.ListMembers(ctx, roomID)
	if err != nil {
		return found, 0, err
	}
	for _, row := range rows {
		if !row.RemovedAt.Valid {
			active++
		}
		if row.ID == id {
			found = row
		}
	}
	if found.ID == 0 {
		return found, 0, userError{http.StatusNotFound, "ไม่พบคนนี้ในห้อง"}
	}
	return found, active, nil
}

var errRoomFull = userError{http.StatusConflict, "ห้องนี้เต็มแล้ว"}

// addMember คือเพื่อนที่เพิ่งเข้าห้องใส่ชื่อตัวเอง
func (s *server) addMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	name, ok := readMemberName(w, r)
	if !ok {
		return
	}
	s.change(w, r, http.StatusCreated, func(q *db.Queries) (any, error) {
		rows, err := q.ListMembers(ctx, roomID)
		if err != nil {
			return nil, err
		}
		active := 0
		for _, row := range rows {
			if !row.RemovedAt.Valid {
				active++
			}
		}
		if active >= maxMembers {
			return nil, errRoomFull
		}
		id, err := q.CreateMember(ctx, db.CreateMemberParams{RoomID: roomID, Name: name})
		return idResponse{id}, nameTaken(err)
	})
}

func (s *server) renameMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	name, ok := readMemberName(w, r)
	if !ok {
		return
	}
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		if err := checkMembers(ctx, q, roomID, id); err != nil {
			return nil, err
		}
		err := q.RenameMember(ctx, db.RenameMemberParams{ID: id, RoomID: roomID, Name: name})
		return idResponse{id}, nameTaken(err)
	})
}

// removeMember เอาคนออกจากห้องได้เมื่อไม่มีอะไรค้าง ประวัติเก่ายังอยู่ครบ
func (s *server) removeMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		m, active, err := findMember(ctx, q, roomID, id)
		if err != nil {
			return nil, err
		}
		if m.RemovedAt.Valid {
			return idResponse{id}, nil // มีคนเอาออกไปก่อนแล้ว
		}
		if active == 1 {
			return nil, userError{http.StatusConflict, "ห้องต้องมีอย่างน้อย 1 คน"}
		}
		if err := checkNothingLeft(ctx, q, roomID, m); err != nil {
			return nil, err
		}
		if err := q.DeleteMemberPush(ctx, id); err != nil {
			return nil, err
		}
		return idResponse{id}, q.SetMemberRemoved(ctx, db.SetMemberRemovedParams{ID: id, RoomID: roomID, Removed: true})
	})
}

// checkNothingLeft ตรวจยอดค้าง การจ่ายที่รอยืนยัน และค่าประจำที่คนนี้เป็นคนจ่าย
func checkNothingLeft(ctx context.Context, q *db.Queries, roomID int64, m db.ListMembersRow) error {
	members, err := q.ListMembers(ctx, roomID)
	if err != nil {
		return err
	}
	shareRows, err := q.ListExpenseShares(ctx, roomID)
	if err != nil {
		return err
	}
	settlementRows, err := q.ListSettlements(ctx, roomID)
	if err != nil {
		return err
	}
	for _, row := range settlementRows {
		if (row.FromID == m.ID || row.ToID == m.ID) && money.Status(row.Status) == money.StatusPending {
			return userError{http.StatusConflict, m.Name + " มีการจ่ายที่รอยืนยันอยู่ ยืนยันให้เสร็จก่อน"}
		}
	}
	expenses, settlements := toExpenses(shareRows), toSettlements(settlementRows)
	for _, other := range members {
		if other.ID != m.ID && money.Balance(m.ID, other.ID, expenses, settlements) != 0 {
			return userError{http.StatusConflict, m.Name + " กับ " + other.Name + " ยังมียอดค้างกัน จ่ายให้ครบก่อน"}
		}
	}
	items, err := q.ListRecurring(ctx, roomID)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.PayerID == m.ID {
			return userError{http.StatusConflict, m.Name + " เป็นคนจ่าย “" + item.Title + "” ทุกเดือน เปลี่ยนคนจ่ายก่อน"}
		}
	}
	return nil
}

func (s *server) restoreMember(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		m, active, err := findMember(ctx, q, roomID, id)
		if err != nil {
			return nil, err
		}
		if m.RemovedAt.Valid && active >= maxMembers {
			return nil, errRoomFull
		}
		return idResponse{id}, q.SetMemberRemoved(ctx, db.SetMemberRemovedParams{ID: id, RoomID: roomID, Removed: false})
	})
}
