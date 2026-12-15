package cloudsandbox

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestServerLogin(t *testing.T) {
	store, err := Open(t.TempDir() + "/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	srv := NewServer(store, "admin", "secret")

	// wrong password
	form := url.Values{"username": {"admin"}, "password": {"bad"}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatalf("status=%d", w.Code)
	}

	// correct
	form = url.Values{"username": {"admin"}, "password": {"secret"}}
	req = httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != 303 && w.Code != 302 {
		t.Fatalf("status=%d", w.Code)
	}
	if len(w.Result().Cookies()) == 0 {
		t.Fatalf("no cookie")
	}
}

func TestServerRejectsEmptyConfiguredCredentials(t *testing.T) {
	store, err := Open(t.TempDir() + "/t.db")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	srv := NewServer(store, "", "")

	form := url.Values{"username": {""}, "password": {""}}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	srv.Routes().ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestLoginRejectsInsecureDefaultPassword(t *testing.T) {
	db := filepath.Join(t.TempDir(), "sandbox.db")
	st, err := Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := NewServer(st, "admin", "admin123")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	resp, err := http.PostForm(ts.URL+"/login", url.Values{"username": {"admin"}, "password": {"admin123"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}

func TestLoginFailsClosedWhenRandFails(t *testing.T) {
	db := filepath.Join(t.TempDir(), "sandbox.db")
	st, err := Open(db)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := NewServer(st, "admin", "pass123")
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	old := randRead
	randRead = func([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
	defer func() { randRead = old }()

	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.PostForm(ts.URL+"/login", url.Values{"username": {"admin"}, "password": {"pass123"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}
