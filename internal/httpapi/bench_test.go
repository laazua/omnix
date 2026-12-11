package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"omnix/internal/domain"
	"omnix/internal/store"
	"path/filepath"
	"testing"
)

func setupBenchDB(b *testing.B) {
	b.Helper()
	store.DBPath = filepath.Join(b.TempDir(), "bench.db")
	sessionSecret = "bench-secret"
	if err := store.InitDB(); err != nil {
		b.Fatalf("initDB: %v", err)
	}
}

func BenchmarkListResources(b *testing.B) {
	setupBenchDB(b)
	for i := 0; i < 200; i++ {
		_, _, err := store.CreateResource(map[string]string{
			"name": fmt.Sprintf("vm-%03d", i), "type": "云主机", "status": "在用",
			"owner": "o", "department": "d", "ip": fmt.Sprintf("10.0.%d.%d", i/256, i%256),
			"expires_on": "2026-12-31",
		}, "bench")
		if err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := store.ListResources("", "云主机", "在用", "d", "current", "")
		if err != nil {
			b.Fatal(err)
		}
		if len(items) == 0 {
			b.Fatal("empty")
		}
	}
}

func BenchmarkUpsertSyncedResource(b *testing.B) {
	setupBenchDB(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := store.UpsertSyncedResourceForAccount(0, map[string]string{
			"name": "vm-1", "type": "云主机", "provider": "阿里云", "external_id": "i-1",
			"spec": "ecs.g7", "ip": "1.1.1.1", "region": "cn-hz", "status": "在用",
		}, "bench")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkImportCSV(b *testing.B) {
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		setupBenchDB(b)
		rows := make([]map[string]string, 0, 100)
		for j := 0; j < 100; j++ {
			rows = append(rows, map[string]string{
				"name": fmt.Sprintf("vm-%03d", j), "type": "云主机", "status": "在用",
				"owner": "o", "department": "d", "provider": "阿里云",
				"external_id": fmt.Sprintf("i-%03d", j), "region": "cn-hz",
			})
		}
		b.StartTimer()
		n, warnings, err := store.ImportCSV(rows, "bench")
		if err != nil {
			b.Fatalf("err=%v warnings=%v", err, warnings)
		}
		if n != 100 {
			b.Fatalf("n=%d", n)
		}
	}
}

func BenchmarkExportCSV(b *testing.B) {
	setupBenchDB(b)
	for i := 0; i < 200; i++ {
		_, _, err := store.CreateResource(map[string]string{
			"name": fmt.Sprintf("vm-%03d", i), "type": "云主机", "status": "在用",
			"owner": "o", "department": "d", "ip": fmt.Sprintf("10.0.%d.%d", i/256, i%256),
		}, "bench")
		if err != nil {
			b.Fatal(err)
		}
	}
	resources, err := store.ListResources("", "", "", "", "all", "")
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write(append(append([]string{}, domain.Columns...), "id", "created_at", "updated_at"))
		for _, r := range resources {
			_ = w.Write([]string{r.Name, r.Type, r.Provider, r.ExternalID, r.CloudAccountIDString(), r.Spec, r.IP, r.PrivateIP, r.Region, r.Status, r.Owner, r.Department, r.BusinessSystem, r.CostCenter, r.PurchasedOn, r.ExpiresOn, r.BillingCycle, r.CostAmount, r.Currency, r.ReleasedAt, r.Tags, r.Notes, fmt.Sprint(r.ID), r.CreatedAt, r.UpdatedAt})
		}
		w.Flush()
		if buf.Len() == 0 {
			b.Fatal("empty")
		}
	}
}
