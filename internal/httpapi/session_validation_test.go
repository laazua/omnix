package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"omnix/internal/store"
)

func TestSessionExpiredRejected(t *testing.T) {
	resetLoginLimiter()
	store.DBPath = t.TempDir() + "/t.db"
	sessionSecret = "test-secret"
	sessionTTL = time.Millisecond
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser("u1", "pw12345", "admin"); err != nil {
		t.Fatal(err)
	}
	u, _ := store.GetUser("u1")
	tok := signSession("u1", u.SessionVersion, time.Now().Add(-2*time.Hour))
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tok})
	if _, ok := parseSession(req); ok {
		t.Fatal("expected expired session rejected")
	}
	sessionTTL = defaultSessionTTL
}

func TestSessionVersionMismatchRejected(t *testing.T) {
	resetLoginLimiter()
	store.DBPath = t.TempDir() + "/t.db"
	sessionSecret = "test-secret"
	sessionTTL = time.Hour
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser("u1", "pw12345", "admin"); err != nil {
		t.Fatal(err)
	}
	u, _ := store.GetUser("u1")
	// token with wrong version
	tok := signSession("u1", u.SessionVersion+1, time.Now())
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tok})
	if _, ok := parseSession(req); ok {
		t.Fatal("expected version mismatch rejected")
	}
}

func TestSessionTamperedRejected(t *testing.T) {
	resetLoginLimiter()
	store.DBPath = t.TempDir() + "/t.db"
	sessionSecret = "test-secret"
	sessionTTL = time.Hour
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser("u1", "pw12345", "admin"); err != nil {
		t.Fatal(err)
	}
	u, _ := store.GetUser("u1")
	tok := signSession("u1", u.SessionVersion, time.Now())
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tok + "x"})
	if _, ok := parseSession(req); ok {
		t.Fatal("expected tampered rejected")
	}
}
