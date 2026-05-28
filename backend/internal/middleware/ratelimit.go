package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/time/rate"
)

// RateLimit returns middleware enforcing N requests per hour per client IP using a token bucket.
// Responds with 429 + Retry-After and X-RateLimit-* headers on limit.
func RateLimit(perHour int) echo.MiddlewareFunc {
	if perHour <= 0 {
		// no-op
		return func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c echo.Context) error { return next(c) }
		}
	}
	store := newIPLimiterStore(perHour)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ip := clientIP(c.Request())
			lim := store.get(ip)
			res := lim.ReserveN(time.Now(), 1)
			h := c.Response().Header()
			h.Set("X-RateLimit-Limit", fmt.Sprint(perHour))
			if !res.OK() {
				h.Set("Retry-After", "3600")
				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"error": "rate limit exceeded",
					"code":  "rate_limited",
				})
			}
			delay := res.DelayFrom(time.Now())
			if delay > 0 {
				res.Cancel()
				h.Set("Retry-After", fmt.Sprintf("%.0f", delay.Seconds()))
				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"error": "rate limit exceeded",
					"code":  "rate_limited",
				})
			}
			tokens := lim.TokensAt(time.Now())
			h.Set("X-RateLimit-Remaining", fmt.Sprintf("%.0f", tokens))
			return next(c)
		}
	}
}

type ipLimiterStore struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	r        rate.Limit
	burst    int
}

func newIPLimiterStore(perHour int) *ipLimiterStore {
	// perHour requests across 3600 seconds.
	return &ipLimiterStore{
		limiters: map[string]*rate.Limiter{},
		r:        rate.Limit(float64(perHour) / 3600.0),
		burst:    perHour,
	}
}

func (s *ipLimiterStore) get(ip string) *rate.Limiter {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.limiters[ip]
	if !ok {
		l = rate.NewLimiter(s.r, s.burst)
		s.limiters[ip] = l
	}
	return l
}

func clientIP(r *http.Request) string {
	if xf := r.Header.Get("X-Forwarded-For"); xf != "" {
		if i := strings.IndexByte(xf, ','); i >= 0 {
			return strings.TrimSpace(xf[:i])
		}
		return strings.TrimSpace(xf)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
