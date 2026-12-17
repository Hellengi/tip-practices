package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"example.com/pz10-auth/internal/http/respond"
)

func RateLimit(limit int, window time.Duration) func(http.Handler) http.Handler {
	var mu sync.Mutex
	hits := map[string][]time.Time{}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			now := time.Now()
			mu.Lock()
			fresh := hits[ip][:0]
			for _, t := range hits[ip] {
				if now.Sub(t) < window {
					fresh = append(fresh, t)
				}
			}
			blocked := len(fresh) >= limit
			if !blocked {
				fresh = append(fresh, now)
			}
			hits[ip] = fresh
			mu.Unlock()
			if blocked {
				respond.Error(w, http.StatusTooManyRequests, "too_many_attempts")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
