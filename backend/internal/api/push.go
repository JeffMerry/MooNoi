package api

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"moonoi/internal/db"
	"moonoi/internal/money"
)

const maxPushPerRoom = 100

// notice คือแจ้งเตือนหนึ่งข้อความถึงคนหนึ่งคน
type notice struct {
	memberID int64
	text     string
}

// pushPayload คือสิ่งที่ sw.js ในเครื่องผู้ใช้ได้รับ
type pushPayload struct {
	Title  string `json:"title"`
	Body   string `json:"body"`
	RoomID int64  `json:"roomId"`
}

// pusher ส่งแจ้งเตือนเข้าเครื่อง ถ้า gone = true แปลว่าเครื่องนั้นเลิกรับไปแล้ว
type pusher func(ctx context.Context, target db.ListPushTargetsRow, payload []byte) (gone bool, err error)

// newPusher สร้างตัวส่งจากกุญแจลับ แล้วคืนกุญแจสาธารณะที่คู่กันไว้ให้เบราว์เซอร์ใช้สมัคร
func newPusher(privateKey, subscriber string) (pusher, string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(privateKey)
	if err != nil {
		return nil, "", err
	}
	key, err := ecdh.P256().NewPrivateKey(raw)
	if err != nil {
		return nil, "", err
	}
	publicKey := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	client := &http.Client{
		Timeout: 10 * time.Second,
		// ไม่ตามไปที่อื่น เพราะเราตรวจไว้เฉพาะปลายทางแรก
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	send := func(ctx context.Context, target db.ListPushTargetsRow, payload []byte) (bool, error) {
		res, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
			Endpoint: target.Endpoint,
			Keys:     webpush.Keys{P256dh: target.P256dh, Auth: target.Auth},
		}, &webpush.Options{
			HTTPClient:      client,
			Subscriber:      subscriber,
			TTL:             int((24 * time.Hour).Seconds()),
			Urgency:         webpush.UrgencyHigh,
			VAPIDPublicKey:  publicKey,
			VAPIDPrivateKey: privateKey,
		})
		if err != nil {
			return false, err
		}
		defer res.Body.Close()
		if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone {
			return true, nil
		}
		if res.StatusCode >= 300 {
			return false, errors.New("ปลายทางตอบ " + res.Status)
		}
		return false, nil
	}
	return send, publicKey, nil
}

// notify ส่งแจ้งเตือนเบื้องหลัง คนที่กดไม่ต้องรอ เรียกหลังบันทึกสำเร็จแล้วเท่านั้น
func (s *server) notify(roomID int64, notices []notice) {
	if s.push == nil || len(notices) == 0 {
		return
	}
	s.sending.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := s.send(ctx, roomID, notices); err != nil {
			log.Println("ส่งแจ้งเตือนไม่สำเร็จ:", err)
		}
	})
}

func (s *server) send(ctx context.Context, roomID int64, notices []notice) error {
	q := db.New(s.db)
	texts := make(map[int64]string)
	var ids []int64
	for _, n := range notices {
		texts[n.memberID] = n.text
		ids = append(ids, n.memberID)
	}
	targets, err := q.ListPushTargets(ctx, db.ListPushTargetsParams{RoomID: roomID, MemberIds: ids})
	if err != nil || len(targets) == 0 {
		return err
	}
	room, err := q.GetRoom(ctx, roomID)
	if err != nil {
		return err
	}
	for _, target := range targets {
		payload, err := json.Marshal(pushPayload{room.Name, texts[target.MemberID], roomID})
		if err != nil {
			return err
		}
		gone, err := s.push(ctx, target, payload)
		if err != nil {
			// ไม่ log endpoint เพราะใครรู้ก็ใช้ส่งแจ้งเตือนเข้าเครื่องนั้นได้
			var urlErr *url.Error
			if errors.As(err, &urlErr) {
				err = urlErr.Err
			}
			log.Println("ส่งแจ้งเตือนไม่สำเร็จ:", err)
			continue
		}
		if gone {
			if err := q.DeleteDeadEndpoint(ctx, target.Endpoint); err != nil {
				return err
			}
		}
	}
	return nil
}

// allowedEndpoint รับเฉพาะบริการแจ้งเตือนของเบราว์เซอร์จริง
// ไม่อย่างนั้นใครก็หลอกให้ server ยิง request ไปที่ไหนก็ได้
func allowedEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || len(endpoint) > 2000 {
		return false
	}
	host := u.Hostname()
	return host == "fcm.googleapis.com" ||
		host == "updates.push.services.mozilla.com" ||
		strings.HasSuffix(host, ".push.apple.com") ||
		strings.HasSuffix(host, ".notify.windows.com")
}

type pushRequest struct {
	MemberID int64        `json:"memberId"`
	Endpoint string       `json:"endpoint"`
	Keys     webpush.Keys `json:"keys"`
}

func validKeys(keys webpush.Keys) bool {
	p256dh, err := base64.RawURLEncoding.DecodeString(keys.P256dh)
	if err != nil {
		return false
	}
	auth, err := base64.RawURLEncoding.DecodeString(keys.Auth)
	if err != nil || len(auth) != 16 {
		return false
	}
	_, err = ecdh.P256().NewPublicKey(p256dh)
	return err == nil
}

// pushStatus บอกกุญแจสาธารณะ และเครื่องนี้เปิดแจ้งเตือนของคนนี้ในห้องนี้อยู่ไหม
func (s *server) pushStatus(w http.ResponseWriter, r *http.Request) {
	var req pushRequest
	if !readJSON(w, r, &req) {
		return
	}
	on, err := db.New(s.db).IsPushOn(r.Context(), db.IsPushOnParams{
		RoomID: roomIDFrom(r), Endpoint: req.Endpoint, MemberID: req.MemberID,
	})
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"key": s.pushKey, "on": on})
}

func (s *server) turnPushOn(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roomID := roomIDFrom(r)
	var req pushRequest
	if !readJSON(w, r, &req) {
		return
	}
	if s.push == nil || !allowedEndpoint(req.Endpoint) || !validKeys(req.Keys) {
		writeError(w, http.StatusBadRequest, "เบราว์เซอร์นี้ยังใช้แจ้งเตือนไม่ได้")
		return
	}
	done := s.change(w, r, http.StatusOK, func(q *db.Queries) (any, error) {
		if err := checkMembers(ctx, q, roomID, req.MemberID); err != nil {
			return nil, err
		}
		count, err := q.CountPushSubscriptions(ctx, roomID)
		if err != nil {
			return nil, err
		}
		if count >= maxPushPerRoom {
			return nil, userError{http.StatusConflict, "ห้องนี้เปิดแจ้งเตือนครบจำนวนเครื่องแล้ว"}
		}
		return map[string]bool{"on": true}, q.SavePushSubscription(ctx, db.SavePushSubscriptionParams{
			RoomID: roomID, MemberID: req.MemberID, Endpoint: req.Endpoint,
			P256dh: req.Keys.P256dh, Auth: req.Keys.Auth,
		})
	})
	if done {
		s.notify(roomID, []notice{{req.MemberID, "เปิดแจ้งเตือนแล้ว ถ้ามีเรื่องเงินในห้องนี้จะบอกที่นี่"}})
	}
}

func (s *server) turnPushOff(w http.ResponseWriter, r *http.Request) {
	var req pushRequest
	if !readJSON(w, r, &req) {
		return
	}
	err := db.New(s.db).DeletePushSubscription(r.Context(), db.DeletePushSubscriptionParams{
		RoomID: roomIDFrom(r), Endpoint: req.Endpoint,
	})
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"on": false})
}

func memberNames(ctx context.Context, q *db.Queries, roomID int64) (map[int64]string, error) {
	rows, err := q.ListMembers(ctx, roomID)
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string)
	for _, row := range rows {
		names[row.ID] = row.Name
	}
	return names, nil
}

// newExpenseNotices บอกทุกคนที่เกี่ยวกับรายการใหม่ ยกเว้นคนที่กดเพิ่มเอง
func newExpenseNotices(ctx context.Context, q *db.Queries, roomID int64, req expenseRequest, shares map[int64]int64) ([]notice, error) {
	names, err := memberNames(ctx, q, roomID)
	if err != nil {
		return nil, err
	}
	added := names[req.CreatedByID] + " เพิ่ม " + req.Title
	var notices []notice
	if req.PayerID != req.CreatedByID {
		notices = append(notices, notice{req.PayerID, added + " " + money.Baht(req.AmountSatang) + " บาท คุณเป็นคนจ่าย"})
		added += " ที่ " + names[req.PayerID] + " จ่าย"
	}
	for memberID, amount := range shares {
		if memberID != req.PayerID && memberID != req.CreatedByID && amount > 0 {
			notices = append(notices, notice{memberID, added + " ส่วนของคุณ " + money.Baht(amount) + " บาท"})
		}
	}
	return notices, nil
}

// settlementNotice บอกคนรับว่ามีคนแจ้งโอน ถ้าจ่ายรายการเดียวจะบอกชื่อรายการด้วย
func settlementNotice(ctx context.Context, q *db.Queries, roomID int64, req settlementRequest, expenseIDs []int64) ([]notice, error) {
	names, err := memberNames(ctx, q, roomID)
	if err != nil {
		return nil, err
	}
	text := names[req.FromID] + " แจ้งว่าโอนแล้ว " + money.Baht(req.AmountSatang) + " บาท"
	if len(expenseIDs) == 1 {
		expenses, err := q.ListExpenses(ctx, roomID)
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(expenses, func(e db.ListExpensesRow) bool { return e.ID == expenseIDs[0] })
		if i >= 0 {
			text += " (" + expenses[i].Title + ")"
		}
	}
	return []notice{{req.ToID, text + " เข้ามายืนยันได้เลย"}}, nil
}
