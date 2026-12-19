package store

import "testing"

func TestCreateExternalCredential(t *testing.T) {
	setupReleaseTestDB(t)
	id, err := CreateReleaseCredential("repo", "external", "ssh_key", "git", 0, "PRIVATE-KEY", "{}")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseCredential(id)
	if err != nil || got == nil {
		t.Fatalf("got=%v err=%v", got, err)
	}
	if got.Type != "external" || got.AuthType != "ssh_key" || !got.HasSecret || got.SecretMask == "" {
		t.Fatalf("got=%+v", got)
	}
	if _, err := CreateReleaseCredential("bad", "external", "token", "", 0, "", "{}"); err == nil {
		t.Fatal("expected error")
	}
}
