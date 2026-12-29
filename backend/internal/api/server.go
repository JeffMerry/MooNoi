package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"moonoi/internal/money"
)

type server struct {
	db  *pgxpool.Pool
	now func() time.Time // test เปลี่ยนวันที่ได้

	push    pusher // nil = ไม่ได้ตั้งกุญแจ ปิดแจ้งเตือน
	pushKey string // กุญแจสาธารณะให้เบราว์เซอร์
	sending sync.WaitGroup
}

// New ผูก URL แต่ละอันเข้ากับฟังก์ชันที่จัดการ และเริ่มงานประจำวัน
// pushPrivateKey ว่างได้ ถ้าไม่ใช้แจ้งเตือน
func New(ctx context.Context, db *pgxpool.Pool, allowedOrigin, pushPrivateKey string) (http.Handler, error) {
	s := &server{db: db, now: time.Now}
	if pushPrivateKey != "" {
		var err error
		if s.push, s.pushKey, err = newPusher(pushPrivateKey, allowedOrigin); err != nil {
			return nil, err
		}
	}
	go s.runDaily(ctx)
	return s.routes(allowedOrigin), nil
}

func (s *server) routes(allowedOrigin string) http.Handler {
	mux := http.NewServeMux()
	// สองอันนี้ไม่ต้องมี token จึงจำกัดจำนวนครั้งต่อ IP
	mux.HandleFunc("POST /api/rooms", s.limit(newLimiter(10, time.Hour), s.createRoom))
	mux.HandleFunc("POST /api/rooms/join", s.limit(newLimiter(10, time.Minute), s.joinRoom))
	mux.HandleFunc("GET /api/room", s.requireRoom(s.getRoom))
	mux.HandleFunc("PUT /api/room", s.requireRoom(s.renameRoom))
	mux.HandleFunc("POST /api/room/code", s.requireRoom(s.changeRoomCode))
	mux.HandleFunc("POST /api/members", s.requireRoom(s.addMember))
	mux.HandleFunc("PUT /api/members/{id}", s.requireRoom(s.renameMember))
	mux.HandleFunc("DELETE /api/members/{id}", s.requireRoom(s.removeMember))
	mux.HandleFunc("POST /api/members/{id}/restore", s.requireRoom(s.restoreMember))
	mux.HandleFunc("POST /api/expenses", s.requireRoom(s.createExpense))
	mux.HandleFunc("PUT /api/expenses/{id}", s.requireRoom(s.updateExpense))
	mux.HandleFunc("DELETE /api/expenses/{id}", s.requireRoom(s.deleteExpense))
	mux.HandleFunc("GET /api/balances", s.requireRoom(s.listBalances))
	mux.HandleFunc("GET /api/history", s.requireRoom(s.listHistory))
	mux.HandleFunc("POST /api/settlements", s.requireRoom(s.createSettlement))
	mux.HandleFunc("POST /api/settlements/{id}/confirm", s.requireRoom(s.decideSettlement(money.StatusConfirmed)))
	mux.HandleFunc("POST /api/settlements/{id}/reject", s.requireRoom(s.decideSettlement(money.StatusRejected)))
	mux.HandleFunc("POST /api/recurring/sync", s.requireRoom(s.syncRecurring))
	mux.HandleFunc("POST /api/recurring", s.requireRoom(s.createRecurring))
	mux.HandleFunc("PUT /api/recurring/{id}", s.requireRoom(s.updateRecurring))
	mux.HandleFunc("DELETE /api/recurring/{id}", s.requireRoom(s.deactivateRecurring))
	mux.HandleFunc("POST /api/recurring/{id}/record", s.requireRoom(s.recordRecurringAmount))
	mux.HandleFunc("POST /api/push/status", s.requireRoom(s.pushStatus))
	mux.HandleFunc("POST /api/push/on", s.requireRoom(s.turnPushOn))
	mux.HandleFunc("POST /api/push/off", s.requireRoom(s.turnPushOff))
	return cors(allowedOrigin, mux)
}

// cors อนุญาตให้เว็บจาก origin เดียวเรียก API ได้
func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Room-Token")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type roomIDKey struct{}

// requireRoom ตรวจ token ก่อนปล่อยให้ request ไปต่อ
func (s *server) requireRoom(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Room-Token")

		var roomID int64
		err := s.db.QueryRow(r.Context(),
			"SELECT id FROM rooms WHERE secret_token = $1", token).Scan(&roomID)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusUnauthorized, "ห้องนี้เปลี่ยนรหัสแล้ว ขอรหัสใหม่จากเพื่อน")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), roomIDKey{}, roomID)
		next(w, r.WithContext(ctx))
	}
}

func roomIDFrom(r *http.Request) int64 {
	return r.Context().Value(roomIDKey{}).(int64)
}

// pathID อ่าน {id} จาก URL
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "ข้อมูลไม่ถูกต้อง")
		return 0, false
	}
	return id, true
}

// readJSON อ่าน body ใส่ตัวแปรที่ target ชี้อยู่ (จำกัด 1 MB)
func readJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	body := http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(body).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "ข้อมูลไม่ถูกต้อง")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("ส่งคำตอบไม่สำเร็จ:", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func serverError(w http.ResponseWriter, err error) {
	log.Println("error:", err)
	writeError(w, http.StatusInternalServerError, "ระบบมีปัญหา ลองใหม่อีกครั้ง")
}
