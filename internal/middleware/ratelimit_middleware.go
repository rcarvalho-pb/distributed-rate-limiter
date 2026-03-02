package middleware

import (
	"net"
	"net/http"

	"github.com/rcarvalho-pb/rate_limiter_traffic_shaper-go/internal/limiter"
)

func RateLimitMiddleware(l *limiter.LocalLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !l.Allow(key) {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
