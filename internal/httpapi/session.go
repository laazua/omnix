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
	"net/http"
	"omnix/internal/store"
	"strings"
)

const sessionCookie = "omnix_session"
const csrfCookie = "omnix_csrf"
const csrfField = "csrf_token"

const defaultSessionSecret = "dev-only-secret"

type csrfKey struct{}

var sessionSecret = store.EnvOr("OMNIX_SECRET", defaultSessionSecret)

// LoadSessionSecretFromEnv reloads the session secret after dotenv loading.
func LoadSessionSecretFromEnv() {
	sessionSecret = store.EnvOr("OMNIX_SECRET", defaultSessionSecret)
}

// ValidateSessionSecret rejects missing or known-default secrets.
func ValidateSessionSecret() error {
	if strings.TrimSpace(sessionSecret) == "" || sessionSecret == defaultSessionSecret {
		return fmt.Errorf("OMNIX_SECRET must be set to a non-default value")
	}
	return nil
}

func signSession(username string) string {
	mac := hmac.New(sha256.New, []byte(sessionSecret))
	mac.Write([]byte(username))
	return base64.RawURLEncoding.EncodeToString([]byte(username)) + "." +
		hex.EncodeToString(mac.Sum(nil))
}

func parseSession(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", false
	}
	encoded, signature, ok := strings.Cut(cookie.Value, ".")
	if !ok {
		return "", false
	}
	username, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(sessionSecret))
	mac.Write(username)
	expected := hex.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(expected), []byte(signature)) != 1 {
		return "", false
	}
	return string(username), true
}

func setSession(w http.ResponseWriter, username string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    signSession(username),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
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
		if strings.HasPrefix(r.URL.Path, "/action-callbacks/") {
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
