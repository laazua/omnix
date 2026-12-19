package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"testing"
)

func TestSessionInvalidationAfterPasswordChange(t *testing.T) {
	resetLoginLimiter()
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/users", map[string]any{"username": "u2", "password": "Str0ng!Pass1", "role_ids": []int64{}})
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
	}

	jar2, _ := cookiejar.New(nil)
	c2 := &http.Client{Jar: jar2}
	// bootstrap csrf
	r1, err := c2.Get(env.url("/api/me"))
	if err != nil {
		t.Fatal(err)
	}
	var me map[string]any
	_ = json.NewDecoder(r1.Body).Decode(&me)
	r1.Body.Close()
	csrf, _ := me["csrf"].(string)
	// login
	b, _ := json.Marshal(map[string]any{"username": "u2", "password": "Str0ng!Pass1"})
	req, _ := http.NewRequest(http.MethodPost, env.url("/api/login"), bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrf)
	r2, err := c2.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r2.Body.Close()
	if r2.StatusCode != 200 {
		t.Fatalf("login status=%d", r2.StatusCode)
	}
	// confirm logged in
	r3, _ := c2.Get(env.url("/api/me"))
	if r3.StatusCode != 200 {
		t.Fatalf("me before status=%d", r3.StatusCode)
	}
	r3.Body.Close()

	uid := findUserIDByName(t, env, "u2")
	resp, body = env.putJSON("/api/users/"+itoa64Local(uid), map[string]any{"password": "N3w!Strong1", "role_ids": []int64{}})
	if resp.StatusCode != 200 {
		t.Fatalf("update status=%d body=%s", resp.StatusCode, body)
	}

	r4, _ := c2.Get(env.url("/api/me"))
	if r4.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", r4.StatusCode)
	}
	r4.Body.Close()
}

func findUserIDByName(t *testing.T, env *testEnv, username string) int64 {
	t.Helper()
	resp, body := env.get("/api/users")
	if resp.StatusCode != 200 {
		t.Fatalf("users status=%d body=%s", resp.StatusCode, body)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatal(err)
	}
	items, _ := m["items"].([]any)
	for _, it := range items {
		obj, _ := it.(map[string]any)
		if obj["username"] == username {
			return int64(obj["id"].(float64))
		}
	}
	t.Fatalf("user not found: %s", username)
	return 0
}

func itoa64Local(v int64) string { return fmt.Sprintf("%d", v) }
