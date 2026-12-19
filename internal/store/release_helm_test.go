package store

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"
)

func setupReleaseTestDB(t *testing.T) {
	t.Helper()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	t.Setenv("OMNIX_ENCRYPTION_KEY", key)
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", "")
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateReleaseTaskHelmNormalizesConfig(t *testing.T) {
	setupReleaseTestDB(t)
	id, err := CreateReleaseTask("helm-app", "helm", 1, 0, nil, map[string]any{
		"release_name":  " my-app ",
		"chart":         "oci://registry.example.com/charts/app",
		"chart_version": "1.2.3",
		"values_yaml":   "replicaCount: 2\n",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != "helm" {
		t.Fatalf("type=%q", got.Type)
	}
	if !strings.Contains(got.Config, `"release_name":"my-app"`) {
		t.Fatalf("config=%s", got.Config)
	}
	if !strings.Contains(got.Config, `"namespace":"default"`) {
		t.Fatalf("config=%s", got.Config)
	}
	if !strings.Contains(got.Config, `"helm_bin":"helm"`) {
		t.Fatalf("config=%s", got.Config)
	}
}

func TestCreateReleaseTaskHelmRejectsInvalidConfig(t *testing.T) {
	setupReleaseTestDB(t)
	cases := []map[string]any{
		{"release_name": "", "chart": "repo/app"},
		{"release_name": "app", "chart": ""},
		{"release_name": "-bad", "chart": "repo/app"},
		{"release_name": "app", "chart": "-bad"},
		{"release_name": "app", "chart": "repo/app", "chart_version": "-1"},
		{"release_name": "app", "chart": "repo/app", "values_yaml": "a: [", "namespace": "default"},
	}
	for i, cfg := range cases {
		_, err := CreateReleaseTask("helm-app", "helm", 1, 0, nil, cfg, "admin")
		if err == nil {
			t.Fatalf("case %d expected error", i)
		}
	}
}
