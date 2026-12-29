package api

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// limiter จำกัดจำนวนครั้งต่อ IP ในช่วงเวลาหนึ่ง กันการไล่เดารหัสห้อง
type limiter struct {
	max    int
	window time.Duration

	mu   sync.Mutex // หลาย request ทำงานพร้อมกัน จึงต้องล็อก map ก่อนใช้
	hits map[string]*hit
}

type hit struct {
	count int
	reset time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, hits: make(map[string]*hit)}
}

func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// ล้างของเก่าเมื่อเริ่มเยอะ ไม่ให้กินหน่วยความจำไปเรื่อยๆ
	if len(l.hits) > 10000 {
		for k, h := range l.hits {
			if now.After(h.reset) {
				delete(l.hits, k)
			}
		}
	}

	h := l.hits[key]
	if h == nil || now.After(h.reset) {
		h = &hit{reset: now.Add(l.window)}
		l.hits[key] = h
	}
	h.count++
	return h.count <= l.max
}

func (s *server) limit(l *limiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(clientIP(r), s.now()) {
			writeError(w, http.StatusTooManyRequests, "ลองบ่อยเกินไป รอสักครู่แล้วลองใหม่")
			return
		}
		next(w, r)
	}
}

// clientIP คืน IP ของผู้ใช้ ถ้า request มาจาก proxy ในเครื่องหรือเครือข่ายภายใน (เช่น Caddy)
// ให้ใช้ค่าสุดท้ายของ X-Forwarded-For ซึ่ง proxy เป็นคนเติมเอง ผู้ใช้ปลอมไม่ได้
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip != nil && (ip.IsLoopback() || ip.IsPrivate()) {
		parts := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if last := strings.TrimSpace(parts[len(parts)-1]); last != "" {
			return last
		}
	}
	return host
}
