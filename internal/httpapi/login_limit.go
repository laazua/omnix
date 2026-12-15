package httpapi

import (
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type loginLimiter struct {
	mu       sync.Mutex
	entries  map[string]*loginLimitEntry
	limit    int
	window   time.Duration
	cooldown time.Duration
	now      func() time.Time
}

type loginLimitEntry struct {
	count        int
	windowFrom   time.Time
	blockedUntil time.Time
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{
		entries:  map[string]*loginLimitEntry{},
		limit:    5,
		window:   5 * time.Minute,
		cooldown: 5 * time.Minute,
		now:      time.Now,
	}
}

var defaultLoginLimiter = newLoginLimiter()

func (l *loginLimiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	e := l.entries[key]
	if e == nil {
		return true, 0
	}
	if !e.blockedUntil.IsZero() && now.Before(e.blockedUntil) {
		return false, e.blockedUntil.Sub(now)
	}
	if now.Sub(e.windowFrom) > l.window {
		delete(l.entries, key)
		return true, 0
	}
	return true, 0
}

func (l *loginLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	e := l.entries[key]
	if e == nil || now.Sub(e.windowFrom) > l.window {
		e = &loginLimitEntry{windowFrom: now}
		l.entries[key] = e
	}
	e.count++
	if e.count >= l.limit {
		e.blockedUntil = now.Add(l.cooldown)
	}
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func loginLimitKey(ip, username string) string {
	return strings.ToLower(strings.TrimSpace(ip)) + "\x00" + strings.ToLower(strings.TrimSpace(username))
}

func clientIP(r *http.Request) string {
	remoteHost, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		remoteHost = strings.TrimSpace(r.RemoteAddr)
	}
	remoteIP := net.ParseIP(remoteHost)
	if remoteIP != nil && isTrustedProxy(remoteIP) {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			parts := strings.Split(xff, ",")
			ip := net.ParseIP(strings.TrimSpace(parts[0]))
			if ip != nil {
				return ip.String()
			}
		}
	}
	if remoteIP != nil {
		return remoteIP.String()
	}
	if remoteHost == "" {
		return "unknown"
	}
	return remoteHost
}

func isTrustedProxy(ip net.IP) bool {
	raw := strings.TrimSpace(os.Getenv("OMNIX_TRUSTED_PROXIES"))
	if raw == "" || ip == nil {
		return false
	}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "/") {
			_, n, err := net.ParseCIDR(part)
			if err == nil && n.Contains(ip) {
				return true
			}
			continue
		}
		p := net.ParseIP(part)
		if p != nil && p.Equal(ip) {
			return true
		}
	}
	return false
}

func resetLoginLimiter() {
	defaultLoginLimiter = newLoginLimiter()
}
