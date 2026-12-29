package api

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"moonoi/internal/db"
	"moonoi/internal/recurring"
)

// inbox แทนเครื่องของเพื่อน เก็บข้อความล่าสุดตาม endpoint
type inbox struct {
	room *testRoom
	mu   sync.Mutex
	got  map[string][]string
	gone map[string]bool
}

func newInbox(room *testRoom) *inbox {
	in := &inbox{room: room, got: map[string][]string{}, gone: map[string]bool{}}
	room.server.push = func(_ context.Context, target db.ListPushTargetsRow, payload []byte) (bool, error) {
		in.mu.Lock()
		defer in.mu.Unlock()
		var p pushPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return false, err
		}
		in.got[target.Endpoint] = append(in.got[target.Endpoint], p.Body)
		return in.gone[target.Endpoint], nil
	}
	room.t.Cleanup(room.server.sending.Wait)
	return in
}

// want รอให้ส่งเสร็จ ตรวจข้อความทั้งหมดที่เพิ่งได้ แล้วล้างกล่อง
func (in *inbox) want(want map[string][]string) {
	in.room.t.Helper()
	in.room.server.sending.Wait()
	if !maps.EqualFunc(in.got, want, slices.Equal) {
		in.room.t.Fatalf("แจ้งเตือน: got %q, want %q", in.got, want)
	}
	clear(in.got)
}

func testKeys(t *testing.T) webpush.Keys {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return webpush.Keys{
		P256dh: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		Auth:   base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
	}
}

// phone เปิดแจ้งเตือนให้หนึ่งเครื่อง แล้วคืน endpoint
func (in *inbox) phone(memberID int64) string {
	in.room.t.Helper()
	endpoint := "https://fcm.googleapis.com/fcm/send/" + rand.Text()
	in.room.call("POST", "/api/push/on", pushRequest{memberID, endpoint, testKeys(in.room.t)}, 200)
	in.room.server.sending.Wait()
	clear(in.got) // ข้อความต้อนรับ
	return endpoint
}

func (room *testRoom) pushOn(memberID int64, endpoint string) bool {
	room.t.Helper()
	var res struct {
		On bool `json:"on"`
	}
	rec := room.send("POST", "/api/push/status", pushRequest{MemberID: memberID, Endpoint: endpoint})
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &res) != nil {
		room.t.Fatalf("push/status: %d %s", rec.Code, rec.Body)
	}
	return res.On
}

func TestPushExpenseAndSettlement(t *testing.T) {
	room := newTestRoom(t)
	in := newInbox(room)
	a, b, c := room.a, room.b, room.c
	phoneA, phoneB, phoneC := in.phone(a), in.phone(b), in.phone(c)

	// คนเพิ่มไม่ได้แจ้งเตือนของตัวเอง
	rice := room.call("POST", "/api/expenses", expenseRequest{"ข้าว", 300000, a, a, []int64{a, b, c}}, 201)
	in.want(map[string][]string{
		phoneB: {"A เพิ่ม ข้าว ส่วนของคุณ 1,000.00 บาท"},
		phoneC: {"A เพิ่ม ข้าว ส่วนของคุณ 1,000.00 บาท"},
	})
	// B เพิ่มแทน A ที่เป็นคนจ่าย
	room.call("POST", "/api/expenses", expenseRequest{"น้ำ", 3000, a, b, []int64{a, b, c}}, 201)
	in.want(map[string][]string{
		phoneA: {"B เพิ่ม น้ำ 30.00 บาท คุณเป็นคนจ่าย"},
		phoneC: {"B เพิ่ม น้ำ ที่ A จ่าย ส่วนของคุณ 10.00 บาท"},
	})
	// บันทึกไม่สำเร็จต้องไม่แจ้ง
	room.call("POST", "/api/expenses", expenseRequest{"x", 100, a, a, []int64{a, 1 << 40}}, 400)
	in.want(map[string][]string{})

	id := room.call("POST", "/api/settlements", settlementRequest{b, a, 100000, rice}, 201)
	in.want(map[string][]string{phoneA: {"B แจ้งว่าโอนแล้ว 1,000.00 บาท (ข้าว) เข้ามายืนยันได้เลย"}})
	room.call("POST", fmt.Sprintf("/api/settlements/%d/reject", id), map[string]int64{"memberId": a}, 200)
	in.want(map[string][]string{phoneB: {"A ยังไม่ได้รับเงิน 1,000.00 บาท ลองเช็กอีกครั้ง"}})
	id = room.call("POST", "/api/settlements", settlementRequest{b, a, 101000, 0}, 201)
	in.want(map[string][]string{phoneA: {"B แจ้งว่าโอนแล้ว 1,010.00 บาท เข้ามายืนยันได้เลย"}})
	room.call("POST", fmt.Sprintf("/api/settlements/%d/confirm", id), map[string]int64{"memberId": a}, 200)
	in.want(map[string][]string{phoneB: {"A ได้รับเงิน 1,010.00 บาทแล้ว"}})
}

func TestPushSubscriptions(t *testing.T) {
	room := newTestRoom(t)
	other := newTestRoom(t)
	in := newInbox(room)
	a, b, c := room.a, room.b, room.c

	on := func(member int64, endpoint string, keys webpush.Keys, want int) {
		t.Helper()
		room.call("POST", "/api/push/on", pushRequest{member, endpoint, keys}, want)
	}
	good := "https://web.push.apple.com/abc"
	on(other.a, good, testKeys(t), 400)
	on(b, good, webpush.Keys{P256dh: "AAAA", Auth: "AAAA"}, 400)
	on(b, "https://example.com/push", testKeys(t), 400)

	phone := in.phone(b)
	if !room.pushOn(b, phone) || room.pushOn(a, phone) || other.pushOn(b, phone) {
		t.Error("สถานะเปิดแจ้งเตือนผิด")
	}
	add := func() {
		t.Helper()
		room.call("POST", "/api/expenses", expenseRequest{"ข้าว", 300, a, a, []int64{a, b, c}}, 201)
	}
	text := []string{"A เพิ่ม ข้าว ส่วนของคุณ 1.00 บาท"}

	// เครื่องเดิมเปลี่ยนเป็น C ต้องได้ของ C ครั้งเดียว ไม่ได้ของ B
	on(c, phone, testKeys(t), 200)
	in.want(map[string][]string{phone: {"เปิดแจ้งเตือนแล้ว ถ้ามีเรื่องเงินในห้องนี้จะบอกที่นี่"}})
	add()
	in.want(map[string][]string{phone: text})

	// ห้องอื่นปิดให้ไม่ได้ ห้องเราปิดได้
	other.call("POST", "/api/push/off", pushRequest{Endpoint: phone}, 200)
	if !room.pushOn(c, phone) {
		t.Error("ห้องอื่นปิดแจ้งเตือนของเราได้")
	}
	room.call("POST", "/api/push/off", pushRequest{Endpoint: phone}, 200)
	add()
	in.want(map[string][]string{})

	// เครื่องที่เลิกรับแล้วถูกลบออกเอง
	phone = in.phone(b)
	in.gone[phone] = true
	add()
	in.want(map[string][]string{phone: text})
	add()
	in.want(map[string][]string{})

	// เปลี่ยนรหัสห้อง ทุกเครื่องหยุดรับ
	phone = in.phone(b)
	var res struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(room.send("POST", "/api/room/code", nil).Body.Bytes(), &res)
	room.token = res.Token
	if room.pushOn(b, phone) {
		t.Error("เปลี่ยนรหัสแล้วยังรับอยู่")
	}

	// ออกจากห้องแล้วกลับมา ต้องเปิดใหม่เอง
	d := room.call("POST", "/api/members", map[string]string{"name": "D"}, 201)
	phone = in.phone(d)
	room.call("DELETE", fmt.Sprintf("/api/members/%d", d), nil, 200)
	room.call("POST", fmt.Sprintf("/api/members/%d/restore", d), nil, 200)
	if room.pushOn(d, phone) {
		t.Error("ออกจากห้องแล้วยังรับอยู่")
	}
}

func TestPushRecurring(t *testing.T) {
	room := newTestRoom(t)
	in := newInbox(room)
	a, b, c := room.a, room.b, room.c
	phoneA, phoneB, phoneC := in.phone(a), in.phone(b), in.phone(c)
	rent := int64(900000)

	remind := func() {
		t.Helper()
		var id int64
		if err := room.server.db.QueryRow(t.Context(), "SELECT room_id FROM members WHERE id = $1", a).Scan(&id); err != nil {
			t.Fatal(err)
		}
		notices, err := room.server.remindRoom(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		room.server.notify(id, notices)
	}

	room.setDate(2027, 1, 4)
	room.call("POST", "/api/recurring", recurringRequest{"ค่าห้อง", &rent, a, 5, false}, 201)
	water := room.call("POST", "/api/recurring", recurringRequest{"ค่าน้ำ", nil, b, 5, false}, 201)
	remind()
	in.want(map[string][]string{})

	// มีคนเปิดแอปก่อน 9 โมง รายการถูกสร้างแล้ว แต่ยังต้องได้เตือน และเตือนครั้งเดียว
	room.setDate(2027, 1, 5)
	room.sync()
	in.want(map[string][]string{})
	remind()
	in.want(map[string][]string{
		phoneB: {"ถึงกำหนด ค่าห้อง ม.ค. แล้ว ส่วนของคุณ 3,000.00 บาท\nถึงกำหนด ค่าน้ำ ม.ค. แล้ว เข้ามากรอกยอดได้เลย"},
		phoneC: {"ถึงกำหนด ค่าห้อง ม.ค. แล้ว ส่วนของคุณ 3,000.00 บาท"},
	})
	remind()
	in.want(map[string][]string{})

	// กรอกยอดแล้วบอกคนที่ต้องหาร และไม่เตือนซ้ำตอนเช้าวันถัดไป
	room.call("POST", fmt.Sprintf("/api/recurring/%d/record", water),
		map[string]any{"period": "2027-01-01", "amountSatang": 30000, "createdById": b}, 201)
	in.want(map[string][]string{
		phoneA: {"B เพิ่ม ค่าน้ำ ม.ค. ส่วนของคุณ 100.00 บาท"},
		phoneC: {"B เพิ่ม ค่าน้ำ ม.ค. ส่วนของคุณ 100.00 บาท"},
	})
	room.setDate(2027, 1, 6)
	remind()
	in.want(map[string][]string{})
}

func TestAllowedEndpoint(t *testing.T) {
	for endpoint, want := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/x":                   true,
		"https://web.push.apple.com/x":                            true,
		"https://updates.push.services.mozilla.com/wpush/x":       true,
		"https://wns2-sg2p.notify.windows.com/w/?token=x":         true,
		"http://fcm.googleapis.com/x":                             false,
		"https://fcm.googleapis.com:8443/x":                       false,
		"https://fcm.googleapis.com@127.0.0.1/x":                  false,
		"https://user@fcm.googleapis.com/x":                       false,
		"https://evilpush.apple.com/x":                            false,
		"https://web.push.apple.com.evil.com/x":                   false,
		"https://127.0.0.1/x":                                     false,
		"":                                                        false,
		"https://web.push.apple.com/" + strings.Repeat("a", 2000): false,
	} {
		if got := allowedEndpoint(endpoint); got != want {
			t.Errorf("%.60s: got %v, want %v", endpoint, got, want)
		}
	}
}

func TestPusher(t *testing.T) {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	send, publicKey, err := newPusher(private, "https://moonoi.test")
	if err != nil || publicKey != public {
		t.Fatalf("กุญแจสาธารณะไม่ตรง: %v", err)
	}
	if _, _, err := newPusher("ไม่ใช่กุญแจ", "https://moonoi.test"); err == nil {
		t.Error("กุญแจผิดต้องได้ error")
	}

	status := 201
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "secret") || !strings.HasPrefix(r.Header.Get("Authorization"), "vapid ") {
			t.Error("ข้อความไม่ได้เข้ารหัสหรือไม่ได้เซ็น")
		}
		w.WriteHeader(status)
	}))
	defer srv.Close()
	keys := testKeys(t)
	target := db.ListPushTargetsRow{Endpoint: srv.URL, P256dh: keys.P256dh, Auth: keys.Auth}
	for _, tt := range []struct {
		status   int
		gone, ok bool
	}{{201, false, true}, {410, true, true}, {404, true, true}, {302, false, false}, {500, false, false}} {
		status = tt.status
		gone, err := send(t.Context(), target, []byte("secret"))
		if gone != tt.gone || (err == nil) != tt.ok {
			t.Errorf("%d: gone %v, err %v", tt.status, gone, err)
		}
	}
}

func TestNextDaily(t *testing.T) {
	at := func(day, hour int) time.Time { return time.Date(2027, 1, day, hour, 0, 0, 0, recurring.Bangkok) }
	for _, tt := range []struct{ now, want time.Time }{
		{at(5, 3), at(5, 9)}, {at(5, 9), at(6, 9)}, {at(5, 20), at(6, 9)},
		{time.Date(2027, 1, 4, 23, 0, 0, 0, time.UTC), at(5, 9)},
	} {
		if got := nextDaily(tt.now); !got.Equal(tt.want) {
			t.Errorf("%v: got %v, want %v", tt.now, got, tt.want)
		}
	}
}
