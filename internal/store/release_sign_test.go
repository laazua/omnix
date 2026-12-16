package store

import (
	"testing"
)

func TestCreateReleaseCredentialSSHCAAgent(t *testing.T) {
	setupReleaseTaskTestDB(t)
	id, err := CreateReleaseCredential("ca1", "ssh", "ssh_ca_agent", "root", 22, "", `{"ca_mode":"user","principals":["deploy","ops"],"ttl_seconds":600}`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseCredential(id)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.AuthType != "ssh_ca_agent" || got.Username != "root" {
		t.Fatalf("got=%+v", got)
	}
	if got.Meta == "" || got.Meta == "{}" {
		t.Fatalf("meta=%q", got.Meta)
	}
}

func TestCreateReleaseCredentialSSHCAAgentInvalidMeta(t *testing.T) {
	setupReleaseTaskTestDB(t)
	_, err := CreateReleaseCredential("bad", "ssh", "ssh_ca_agent", "root", 22, "", `{"ca_mode":"nope","principals":[],"ttl_seconds":0}`)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateReleaseCredentialPasswordStillRequiresSecret(t *testing.T) {
	setupReleaseTaskTestDB(t)
	_, err := CreateReleaseCredential("pw", "ssh", "password", "root", 22, "", "{}")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestReleaseSignRequestLifecycle(t *testing.T) {
	setupReleaseTaskTestDB(t)
	err := CreateReleaseSignRequest(ReleaseSignRequest{
		RequestID:    "req-1",
		TaskID:       10,
		TaskRunID:    11,
		CredentialID: 1,
		Mode:         "user",
		PublicKey:    "ssh-ed25519 AAAATEST",
		Principals:   []string{"deploy"},
		TTLSeconds:   600,
		Status:       "pending",
		RequestedBy:  "admin",
		ExpiresAt:    "2099-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	pending, err := PullPendingReleaseSignRequests(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].RequestID != "req-1" {
		t.Fatalf("pending=%+v", pending)
	}
	got, err := SubmitReleaseSignResult("req-1", "signed", "ssh-ed25519-cert-v01@openssh.com AAAACERT", `{"serial":"1"}`, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "signed" || got.CertPEM == "" {
		t.Fatalf("got=%+v", got)
	}
	// idempotent repeat
	got2, err := SubmitReleaseSignResult("req-1", "denied", "", "{}", "late")
	if err != nil {
		t.Fatal(err)
	}
	if got2.Status != "signed" {
		t.Fatalf("idempotency broken: %+v", got2)
	}
	pending2, err := PullPendingReleaseSignRequests(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending2) != 0 {
		t.Fatalf("pending2=%+v", pending2)
	}
}

func TestReleaseSignRequestDenied(t *testing.T) {
	setupReleaseTaskTestDB(t)
	if err := CreateReleaseSignRequest(ReleaseSignRequest{RequestID: "req-2", Mode: "host", PublicKey: "ssh-ed25519 AAAA", Principals: []string{"h1"}, TTLSeconds: 60, Status: "pending", ExpiresAt: "2099-01-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	got, err := SubmitReleaseSignResult("req-2", "denied", "", "{}", "not allowed")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "denied" || got.ErrorText != "not allowed" {
		t.Fatalf("got=%+v", got)
	}
}

func TestListReleaseSignRequests(t *testing.T) {
	setupReleaseTaskTestDB(t)
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(CreateReleaseSignRequest(ReleaseSignRequest{RequestID: "r1", TaskID: 1, TaskRunID: 10, CredentialID: 5, Mode: "user", PublicKey: "ssh-ed25519 AAAA1", Principals: []string{"deploy"}, TTLSeconds: 300, Status: "pending", RequestedBy: "alice", ExpiresAt: "2099-01-01T00:00:00Z"}))
	must(CreateReleaseSignRequest(ReleaseSignRequest{RequestID: "r2", TaskID: 2, TaskRunID: 20, CredentialID: 6, Mode: "host", PublicKey: "ssh-ed25519 AAAA2", Principals: []string{"host1"}, TTLSeconds: 600, Status: "pending", RequestedBy: "bob", ExpiresAt: "2099-01-01T00:00:00Z"}))
	_, err := SubmitReleaseSignResult("r2", "denied", "", "{}", "nope")
	if err != nil {
		t.Fatal(err)
	}

	all, err := ListReleaseSignRequests(ReleaseSignRequestFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("len=%d", len(all))
	}
	if all[0].RequestID != "r2" || all[1].RequestID != "r1" { // desc by id
		t.Fatalf("order=%+v", []string{all[0].RequestID, all[1].RequestID})
	}

	denied, err := ListReleaseSignRequests(ReleaseSignRequestFilter{Status: "denied"})
	if err != nil {
		t.Fatal(err)
	}
	if len(denied) != 1 || denied[0].RequestID != "r2" || denied[0].ErrorText != "nope" {
		t.Fatalf("denied=%+v", denied)
	}

	byTask, err := ListReleaseSignRequests(ReleaseSignRequestFilter{TaskID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(byTask) != 1 || byTask[0].RequestID != "r1" {
		t.Fatalf("byTask=%+v", byTask)
	}

	none, err := ListReleaseSignRequests(ReleaseSignRequestFilter{Status: "signed"})
	if err != nil {
		t.Fatal(err)
	}
	if len(none) != 0 {
		t.Fatalf("none=%+v", none)
	}
}
