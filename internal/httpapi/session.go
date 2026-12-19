package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"omnix/internal/store"
	"strconv"
	"strings"
	"time"
)

const sessionCookie = "omnix_session"
const csrfCookie = "omnix_csrf"
const csrfField = "csrf_token"

const defaultSessionSecret = "dev-only-secret"
const defaultSessionTTL = 12 * time.Hour

type csrfKey struct{}

var sessionSecret = store.EnvOr("OMNIX_SECRET", defaultSessionSecret)
var sessionTTL = parseSessionTTL(store.EnvOr("OMNIX_SESSION_TTL", ""))

// LoadSessionSecretFromEnv reloads the session secret after dotenv loading.
func LoadSessionSecretFromEnv() {
	sessionSecret = store.EnvOr("OMNIX_SECRET", defaultSessionSecret)
	sessionTTL = parseSessionTTL(store.EnvOr("OMNIX_SESSION_TTL", ""))
}

// ValidateSessionSecret rejects missing or known-default secrets.
func ValidateSessionSecret() error {
	if strings.TrimSpace(sessionSecret) == "" || sessionSecret == defaultSessionSecret {
		return fmt.Errorf("OMNIX_SECRET must be set to a non-default value")
	}
	return nil
}

func parseSessionTTL(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultSessionTTL
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return defaultSessionTTL
	}
	return d
}

func sessionNow() time.Time { return time.Now() }

func signPayload(payload string) string {
	mac := hmac.New(sha256.New, []byte(sessionSecret))
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + hex.EncodeToString(mac.Sum(nil))
}

func verifyPayload(value string) (string, bool) {
	encoded, sig, ok := strings.Cut(value, ".")
	if !ok {
		return "", false
	}
	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(sessionSecret))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(sig)) != 1 {
		return "", false
	}
	return string(payload), true
}

func remoteIPFromRequest(r *http.Request) net.IP {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	return net.ParseIP(host)
}

func isHTTPSRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	if r.TLS != nil {
		return true
	}
	if isTrustedProxy(remoteIPFromRequest(r)) {
		proto := strings.TrimSpace(strings.ToLower(r.Header.Get("X-Forwarded-Proto")))
		return proto == "https"
	}
	return false
}

func signSession(username string, sessionVersion int64, now time.Time) string {
	exp := now.Add(sessionTTL).Unix()
	payload := strings.Join([]string{username, strconv.FormatInt(now.Unix(), 10), strconv.FormatInt(exp, 10), strconv.FormatInt(sessionVersion, 10)}, "\x1f")
	return signPayload(payload)
}

func parseSession(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", false
	}
	payload, ok := verifyPayload(cookie.Value)
	if !ok {
		return "", false
	}
	parts := strings.Split(payload, "\x1f")
	if len(parts) != 4 {
		return "", false
	}
	username := parts[0]
	exp, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return "", false
	}
	ver, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil {
		return "", false
	}
	if sessionNow().Unix() > exp {
		return "", false
	}
	user, err := store.GetUser(username)
	if err != nil || user == nil {
		return "", false
	}
	if user.SessionVersion != ver {
		return "", false
	}
	return username, true
}

func setSession(w http.ResponseWriter, r *http.Request, username string) {
	// 读取用户版本；失败则不签发会话。
	user, err := store.GetUser(username)
	if err != nil || user == nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    signSession(username, user.SessionVersion, sessionNow()),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
		MaxAge:   int(sessionTTL / time.Second),
	})
}

func clearSession(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
		MaxAge:   -1,
	})
}

// csrfSeed 返回访客的令牌种子，首次访问时下发新 cookie。
func csrfSeed(w http.ResponseWriter, r *http.Request) string {
	if cookie, err := r.Cookie(csrfCookie); err == nil && len(cookie.Value) == 64 {
		if _, err := hex.DecodeString(cookie.Value); err == nil {
			return cookie.Value
		}
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	seed := hex.EncodeToString(buf)
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookie,
		Value:    seed,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPSRequest(r),
	})
	return seed
}

// csrfToken 用服务端密钥签种子，攻击者即使能写 cookie 也算不出令牌。
func csrfToken(seed string) string {
	mac := hmac.New(sha256.New, []byte(sessionSecret))
	mac.Write([]byte("csrf:" + seed))
	return hex.EncodeToString(mac.Sum(nil))
}

func csrfGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := csrfToken(csrfSeed(w, r))
		if strings.HasPrefix(r.URL.Path, "/action-callbacks/") || strings.HasPrefix(r.URL.Path, "/api/internal/ca-sign/") || strings.HasPrefix(r.URL.Path, "/api/release/webhooks/") {
			ctx := context.WithValue(r.Context(), csrfKey{}, token)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			given := r.FormValue(csrfField)
			if given == "" {
				given = r.Header.Get("X-CSRF-Token")
			}
			if subtle.ConstantTimeCompare([]byte(given), []byte(token)) != 1 {
				http.Error(w, "请求校验失败，请刷新页面后重试", http.StatusForbidden)
				return
			}
		}
		ctx := context.WithValue(r.Context(), csrfKey{}, token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func csrfFromContext(r *http.Request) string {
	token, _ := r.Context().Value(csrfKey{}).(string)
	return token
}
