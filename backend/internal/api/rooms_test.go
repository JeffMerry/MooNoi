package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type roomInfo struct {
	Name       string   `json:"name"`
	InviteCode string   `json:"inviteCode"`
	Token      string   `json:"token"`
	Members    []member `json:"members"`
}

func (room *testRoom) info() roomInfo {
	room.t.Helper()
	var info roomInfo
	if err := json.Unmarshal(room.send("GET", "/api/room", nil).Body.Bytes(), &info); err != nil {
		room.t.Fatal(err)
	}
	return info
}

func TestCreateAndJoinRoom(t *testing.T) {
	room := newTestRoom(t)
	other := newTestRoom(t)

	info := room.info()
	if len(info.InviteCode) != codeLength || info.InviteCode == other.info().InviteCode {
		t.Fatalf("รหัสเชิญผิด: %q", info.InviteCode)
	}
	if len(info.Members) != 3 {
		t.Fatalf("สมาชิก: %+v", info.Members)
	}

	// พิมพ์ตัวเล็กและมีขีดก็เข้าได้
	typed := " " + strings.ToLower(info.InviteCode[:4]) + "-" + info.InviteCode[4:]
	rec := room.send("POST", "/api/rooms/join", map[string]string{"code": typed})
	var joined roomInfo
	_ = json.Unmarshal(rec.Body.Bytes(), &joined)
	if rec.Code != 200 || joined.Token != room.token || joined.Name != "test" {
		t.Fatalf("เข้าห้อง: %d %s", rec.Code, rec.Body)
	}

	room.call("POST", "/api/members", map[string]string{"name": " B "}, 409) // ชื่อซ้ำ
	room.call("POST", "/api/members", map[string]string{"name": "  "}, 400)
	room.call("POST", "/api/members", map[string]string{"name": strings.Repeat("ก", 31)}, 400)

	// ข้อมูลของแต่ละห้องแยกกัน
	room.call("POST", "/api/expenses", expenseRequest{"ข้าว", 5000, room.a, room.a, []int64{room.a, room.b, room.c}}, 201)
	other.wantBalances()
	room.call("POST", "/api/expenses", expenseRequest{"ข้าว", 5000, room.a, room.a, []int64{other.a}}, 400)
}

func TestNewMemberDoesNotChangeOldExpenses(t *testing.T) {
	room := newTestRoom(t)
	room.call("POST", "/api/expenses", expenseRequest{"ข้าว", 5000, room.a, room.a, []int64{room.a, room.b, room.c}}, 201)
	room.call("POST", "/api/members", map[string]string{"name": "D"}, 201)
	room.wantBalances(balance{room.b, room.a, 1666}, balance{room.c, room.a, 1666})
}

func TestJoinIsRateLimited(t *testing.T) {
	room := newTestRoom(t)
	now := time.Now()
	room.server.now = func() time.Time { return now }
	wrong := map[string]string{"code": "AAAAAAAA"}
	for range 10 {
		room.call("POST", "/api/rooms/join", wrong, 404)
	}
	room.call("POST", "/api/rooms/join", wrong, 429)
	now = now.Add(61 * time.Second)
	room.call("POST", "/api/rooms/join", wrong, 404)
}

func TestClientIP(t *testing.T) {
	tests := []struct{ remote, forwarded, want string }{
		{"203.0.113.5:1234", "", "203.0.113.5"},
		{"203.0.113.5:1234", "1.1.1.1", "203.0.113.5"},               // ต่อตรง ปลอม header ไม่ได้
		{"172.18.0.2:1234", "1.1.1.1, 198.51.100.7", "198.51.100.7"}, // ผ่าน Caddy
		{"127.0.0.1:1234", "", "127.0.0.1"},
	}
	for _, tt := range tests {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = tt.remote
		if tt.forwarded != "" {
			r.Header.Set("X-Forwarded-For", tt.forwarded)
		}
		if got := clientIP(r); got != tt.want {
			t.Errorf("%+v: got %s", tt, got)
		}
	}
}
