package httpapi

import (
	"net/http"
	"omnix/internal/store"
	"testing"
)

func TestCreateUserRejectsWeakPassword(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/users", map[string]any{"username": "alice", "password": "weak", "role": "ops"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	u, err := store.GetUser("alice")
	if err != nil {
		t.Fatal(err)
	}
	if u != nil {
		t.Fatalf("user should not be created: %+v", u)
	}
}

func TestUpdateUserRejectsWeakPasswordAndKeepsPassword(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	// create a valid user
	resp, body := env.postJSON("/api/users", map[string]any{"username": "alice", "password": "Str0ng!Pass1", "role": "ops"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", resp.StatusCode, body)
	}
	u, err := store.GetUser("alice")
	if err != nil || u == nil {
		t.Fatalf("get user: %v %v", u, err)
	}
	oldHash := u.PasswordHash
	oldVer := u.SessionVersion

	resp, body = env.putJSON("/api/users/"+itoa(u.ID), map[string]any{"password": "weak", "role_ids": u.RoleIDs})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	got, err := store.GetUser("alice")
	if err != nil || got == nil {
		t.Fatalf("get user: %v %v", got, err)
	}
	if got.PasswordHash != oldHash {
		t.Fatal("password hash changed")
	}
	if got.SessionVersion != oldVer {
		t.Fatalf("session version changed: %d -> %d", oldVer, got.SessionVersion)
	}
}
