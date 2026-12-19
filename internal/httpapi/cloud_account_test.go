package httpapi

import (
	"context"
	"omnix/internal/cloud"
	"omnix/internal/domain"
	"omnix/internal/store"
	"os"
	"testing"
)

func TestCloudAccountEncryptRoundTrip(t *testing.T) {
	os.Setenv("OMNIX_ENCRYPTION_KEY", "test-key")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	ct, nonce, err := store.EncryptSecret("secret-123")
	if err != nil {
		t.Fatal(err)
	}
	if ct == "" || nonce == "" {
		t.Fatal("empty cipher")
	}
	plain, err := store.DecryptSecret(ct, nonce)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "secret-123" {
		t.Fatalf("plain=%s", plain)
	}
}

func TestCloudAccountEncryptNeedsKey(t *testing.T) {
	os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	_, _, err := store.EncryptSecret("x")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMaskAccessKey(t *testing.T) {
	if store.MaskAccessKey("AKIA12345678") != "****5678" {
		t.Fatalf("mask=%s", store.MaskAccessKey("AKIA12345678"))
	}
	if store.MaskAccessKey("short") != "****" {
		t.Fatalf("mask=%s", store.MaskAccessKey("short"))
	}
}

func TestCloudAccountCRUDAndMask(t *testing.T) {
	setupSyncTestDB(t)
	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	id, err := store.CreateCloudAccount("a1", "aliyun", "AKIA12345678", "secret", "", []string{"cn-hangzhou"}, true)
	if err != nil {
		t.Fatal(err)
	}
	items, _ := store.ListCloudAccounts()
	if len(items) != 1 || items[0].SecretMask != "****5678" || !items[0].HasSecret {
		t.Fatalf("items=%+v", items)
	}
	got, _ := store.GetCloudAccount(id)
	if got == nil || got.Name != "a1" || got.Provider != "aliyun" {
		t.Fatalf("got=%+v", got)
	}
	if _, err := store.CreateCloudAccount("a1", "aliyun", "AK", "s", "", []string{"r"}, true); err == nil {
		t.Fatal("expected dup error")
	}
	_, err = store.UpdateCloudAccount(id, "a2", "aliyun", "AKIA99999999", "", "", []string{"cn-beijing"}, false)
	if err != nil {
		t.Fatal(err)
	}
	got, _ = store.GetCloudAccount(id)
	if got.Name != "a2" || got.Enabled || got.Regions[0] != "cn-beijing" {
		t.Fatalf("got=%+v", got)
	}
	sec, err := store.GetCloudAccountSecret(id)
	if err != nil || sec != "secret" {
		t.Fatalf("sec=%q err=%v", sec, err)
	}
	if err := store.DeleteCloudAccount(id); err != nil {
		t.Fatal(err)
	}
	items, _ = store.ListCloudAccounts()
	if len(items) != 0 {
		t.Fatalf("items=%+v", items)
	}
}

func TestProviderRegistry(t *testing.T) {
	reg := cloud.DefaultProviderRegistry()
	for _, name := range []string{"aliyun", "tencent", "aws"} {
		p, err := reg.Get(name)
		if err != nil || p.Provider() != name {
			t.Fatalf("name=%s p=%v err=%v", name, p, err)
		}
	}
	_, err := reg.Get("gcp")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDiscoverUnknownProvider(t *testing.T) {
	reg := cloud.DefaultProviderRegistry()
	_, errs := cloud.DiscoverAccountInstances(context.Background(), reg, domain.CloudAccount{Provider: "gcp", Regions: []string{"r1"}})
	if len(errs) == 0 {
		t.Fatal("expected errs")
	}
}

func TestCloudAccountAPIPermission(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	resp, body := env.postJSON("/api/cloud-accounts", map[string]any{"name": "a1", "provider": "aliyun", "access_key_id": "AKIA12345678", "secret": "sec", "regions": []string{"cn-hangzhou"}, "enabled": true})
	if resp.StatusCode != 201 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	_, _ = env.postJSON("/api/users", map[string]any{"username": "ops2", "password": "Str0ng!Pass1", "role": "ops"})
	env.mustLogin("ops2", "Str0ng!Pass1")
	resp2, _ := env.get("/api/cloud-accounts")
	if resp2.StatusCode != 403 {
		t.Fatalf("status=%d", resp2.StatusCode)
	}
}
