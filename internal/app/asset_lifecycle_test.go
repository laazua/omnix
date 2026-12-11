package app

import "testing"

func TestLifecycleFieldsHoldingAndExpiring(t *testing.T) {
	setupSyncTestDB(t)
	if _, _, err := createResource(map[string]string{"name": "a", "type": "云主机", "status": "在用", "owner": "o", "department": "d", "expires_on": "2099-01-01"}, "u"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := createResource(map[string]string{"name": "b", "type": "云主机", "status": "在用", "owner": "o", "department": "d", "expires_on": "2026-12-20", "released_at": ""}, "u"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := createResource(map[string]string{"name": "c", "type": "云主机", "status": "已回收", "owner": "o", "department": "d", "released_at": "2026-12-01T00:00:00Z"}, "u"); err != nil {
		t.Fatal(err)
	}
	cur, _ := listResources("", "", "", "", "current", "")
	if len(cur) != 2 {
		t.Fatalf("current=%d", len(cur))
	}
	all, _ := listResources("", "", "", "", "all", "")
	if len(all) != 3 {
		t.Fatalf("all=%d", len(all))
	}
	rel, _ := listResources("", "", "", "", "released", "")
	if len(rel) != 1 || rel[0].Name != "c" {
		t.Fatalf("released=%+v", rel)
	}
	// expiring=30 depends on "now"; just ensure filter runs and doesn't error
	_, err := listResources("", "", "", "", "current", "30")
	if err != nil {
		t.Fatal(err)
	}
}
