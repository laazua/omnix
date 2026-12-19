package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"omnix/internal/store"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func setupNotifyTestDB(t *testing.T) {
	t.Helper()
	store.DBPath = t.TempDir() + "/test.db"
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestExpiryBucketsAndSummary(t *testing.T) {
	setupNotifyTestDB(t)
	today := time.Now()
	d30 := today.AddDate(0, 0, 30).Format("2006-01-02")
	d7 := today.AddDate(0, 0, 7).Format("2006-01-02")
	d1 := today.AddDate(0, 0, 1).Format("2006-01-02")
	d2 := today.AddDate(0, 0, 2).Format("2006-01-02")
	for _, r := range []map[string]string{
		{"name": "r30", "type": "云主机", "status": "在用", "owner": "o", "department": "d", "expires_on": d30},
		{"name": "r7", "type": "云主机", "status": "在用", "owner": "o", "department": "d", "expires_on": d7},
		{"name": "r1", "type": "云主机", "status": "在用", "owner": "o", "department": "d", "expires_on": d1},
		{"name": "r2", "type": "云主机", "status": "在用", "owner": "o", "department": "d", "expires_on": d2},
		{"name": "gone", "type": "云主机", "status": "已回收", "owner": "o", "department": "d", "expires_on": d7, "released_at": "2026-01-01T00:00:00Z"},
	} {
		if _, _, err := store.CreateResource(r, "u"); err != nil {
			t.Fatal(err)
		}
	}
	buckets, err := ListExpiryBuckets()
	if err != nil {
		t.Fatal(err)
	}
	if len(buckets) != 3 || len(buckets[0].Items) != 1 || len(buckets[1].Items) != 1 || len(buckets[2].Items) != 1 {
		t.Fatalf("buckets=%+v", buckets)
	}
	if buckets[0].Items[0].Name != "r30" || buckets[1].Items[0].Name != "r7" || buckets[2].Items[0].Name != "r1" {
		t.Fatalf("names=%s %s %s", buckets[0].Items[0].Name, buckets[1].Items[0].Name, buckets[2].Items[0].Name)
	}
	text := ExpirySummaryText(buckets)
	if text == "" || !containsStr(text, "r30") || !containsStr(text, "r7") || !containsStr(text, "r1") || containsStr(text, "r2") || containsStr(text, "gone") {
		t.Fatalf("text=%s", text)
	}
}

func containsStr(s, sub string) bool { return len(s) >= len(sub) && (indexStr(s, sub) >= 0) }
func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestExpiryNotificationNoHitAndDedupe(t *testing.T) {
	setupNotifyTestDB(t)
	os.Unsetenv("OMNIX_DINGTALK_WEBHOOK")
	os.Unsetenv("OMNIX_FEISHU_WEBHOOK")
	os.Unsetenv("OMNIX_WECOM_WEBHOOK")
	os.Unsetenv("OMNIX_SMTP_HOST")
	os.Unsetenv("OMNIX_NOTIFY_EMAIL_TO")

	results, msg, err := RunExpiryNotification(false)
	if err != nil {
		t.Fatal(err)
	}
	if msg != "无到期资源，未发送" || results != nil {
		t.Fatalf("msg=%q results=%v", msg, results)
	}

	// create a hit
	d1 := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	if _, _, err := store.CreateResource(map[string]string{"name": "r1", "type": "云主机", "status": "在用", "owner": "o", "department": "d", "expires_on": d1}, "u"); err != nil {
		t.Fatal(err)
	}
	results, msg, err = RunExpiryNotification(false)
	if err != nil {
		t.Fatal(err)
	}
	if msg != "已发送到期汇总" || len(results) != 4 {
		t.Fatalf("msg=%q results=%v", msg, results)
	}
	for _, r := range results {
		if !r.Skipped {
			t.Fatalf("expected skipped: %+v", r)
		}
	}
	// dedupe
	results2, msg2, err := RunExpiryNotification(false)
	if err != nil {
		t.Fatal(err)
	}
	if msg2 != "今日已发送，跳过" || results2 != nil {
		t.Fatalf("msg=%q results=%v", msg2, results2)
	}
	// force bypasses dedupe check but still runs
	results3, msg3, err := RunExpiryNotification(true)
	if err != nil {
		t.Fatal(err)
	}
	if msg3 != "已发送到期汇总" || len(results3) != 4 {
		t.Fatalf("msg=%q results=%v", msg3, results3)
	}
}

func TestWebhookChannelFailureIsolation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	defer srv.Close()
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	defer ok.Close()

	res := SendWebhook(context.Background(), "dingtalk", srv.URL, "{}")
	if res.OK || res.Skipped {
		t.Fatalf("res=%+v", res)
	}
	res2 := SendWebhook(context.Background(), "feishu", ok.URL, "{}")
	if !res2.OK || res2.Skipped {
		t.Fatalf("res=%+v", res2)
	}
}

func TestSendWebhookDoesNotLeakURLOnError(t *testing.T) {
	secret := "https://example.com/hook?token=SUPERSECRET"
	res := SendWebhook(context.Background(), "dingtalk", secret, "{}")
	if res.OK || res.Skipped {
		t.Fatalf("expected failure: %+v", res)
	}
	if strings.Contains(res.Message, "SUPERSECRET") || strings.Contains(res.Message, "example.com") {
		t.Fatalf("message leaks secret: %q", res.Message)
	}
}

func TestSendWebhookSkippedWhenEmpty(t *testing.T) {
	res := SendWebhook(context.Background(), "feishu", "", "{}")
	if !res.Skipped || res.OK {
		t.Fatalf("unexpected: %+v", res)
	}
}

func TestStartSchedulerStopsOnContextCancel(t *testing.T) {
	t.Setenv("OMNIX_NOTIFY_ENABLED", "true")
	ctx, cancel := context.WithCancel(context.Background())
	before := runtime.NumGoroutine()
	StartScheduler(ctx)
	time.Sleep(20 * time.Millisecond)
	cancel()
	time.Sleep(50 * time.Millisecond)
	after := runtime.NumGoroutine()
	if after > before+2 {
		t.Fatalf("goroutine leak? before=%d after=%d", before, after)
	}
}
