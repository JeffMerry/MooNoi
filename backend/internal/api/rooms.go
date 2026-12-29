package api

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"moonoi/internal/db"
)

const (
	codeAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ" // ไม่มี 0 O 1 I L
	codeLength   = 8
	maxNameLen   = 30
)

func newInviteCode() (string, error) {
	code := make([]byte, codeLength)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			return "", err
		}
		code[i] = codeAlphabet[n.Int64()]
	}
	return string(code), nil
}

// cleanCode ให้พิมพ์ตัวเล็ก เว้นวรรค หรือใส่ขีดมาก็ได้
func cleanCode(code string) string {
	return strings.NewReplacer("-", "", " ", "").Replace(strings.ToUpper(code))
}

func cleanName(w http.ResponseWriter, name, label string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "ต้องใส่"+label)
		return "", false
	}
	if utf8.RuneCountInString(name) > maxNameLen {
		writeError(w, http.StatusBadRequest, label+"ยาวเกินไป")
		return "", false
	}
	return name, true
}

// createRoom สร้างห้องพร้อมสมาชิกคนแรก ไม่ต้องมี token เพราะยังไม่มีห้อง
func (s *server) createRoom(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		Name       string `json:"name"`
		MemberName string `json:"memberName"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	name, ok := cleanName(w, req.Name, "ชื่อห้อง")
	if !ok {
		return
	}
	memberName, ok := cleanName(w, req.MemberName, "ชื่อของคุณ")
	if !ok {
		return
	}
	code, err := newInviteCode()
	if err != nil {
		serverError(w, err)
		return
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback(ctx)
	q := db.New(tx)

	// รหัสเชิญสั้นไว้ให้คนพิมพ์ ส่วน token ยาวไว้ให้เครื่องใช้เรียก API
	token := rand.Text()
	roomID, err := q.CreateRoom(ctx, db.CreateRoomParams{Name: name, SecretToken: token, InviteCode: code})
	if err != nil {
		serverError(w, err)
		return
	}
	memberID, err := q.CreateMember(ctx, db.CreateMemberParams{RoomID: roomID, Name: memberName})
	if err != nil {
		serverError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": roomID, "token": token, "name": name, "memberId": memberID})
}

// joinRoom แลกรหัสเชิญเป็น token ของห้อง
func (s *server) joinRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	room, err := db.New(s.db).GetRoomByInviteCode(r.Context(), cleanCode(req.Code))
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, "ไม่พบห้องนี้ เช็กรหัสอีกครั้ง")
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": room.ID, "token": room.SecretToken, "name": room.Name})
}

func (s *server) getRoom(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	q := db.New(s.db)

	room, err := q.GetRoom(ctx, roomID)
	if err != nil {
		serverError(w, err)
		return
	}
	rows, err := q.ListMembers(ctx, roomID)
	if err != nil {
		serverError(w, err)
		return
	}
	members := []member{}
	for _, row := range rows {
		members = append(members, member{ID: row.ID, Name: row.Name, Removed: row.RemovedAt.Valid})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":         room.ID,
		"name":       room.Name,
		"inviteCode": room.InviteCode,
		"members":    members,
	})
}

func (s *server) renameRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	name, ok := cleanName(w, req.Name, "ชื่อห้อง")
	if !ok {
		return
	}
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		roomID := roomIDFrom(r)
		return idResponse{roomID}, q.RenameRoom(r.Context(), db.RenameRoomParams{ID: roomID, Name: name})
	})
}

// changeRoomCode เปลี่ยนทั้งรหัสเชิญและ token เครื่องที่เคยเข้าไว้จึงหลุดทั้งหมด
// และต้องเข้าใหม่ด้วยรหัสใหม่
func (s *server) changeRoomCode(w http.ResponseWriter, r *http.Request) {
	code, err := newInviteCode()
	if err != nil {
		serverError(w, err)
		return
	}
	token := rand.Text()
	s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		changed, err := q.ChangeRoomCode(r.Context(), db.ChangeRoomCodeParams{
			ID:         roomIDFrom(r),
			OldToken:   r.Header.Get("X-Room-Token"),
			NewToken:   token,
			InviteCode: code,
		})
		if err == nil && changed == 0 {
			err = userError{http.StatusUnauthorized, "มีคนเพิ่งเปลี่ยนรหัสห้อง ขอรหัสใหม่จากเพื่อน"}
		}
		if err != nil {
			return nil, err
		}
		// คนที่หลุดออกไปต้องไม่เห็นยอดผ่านแจ้งเตือนต่อ
		err = q.DeleteRoomPush(r.Context(), roomIDFrom(r))
		return map[string]string{"token": token}, err
	})
}
