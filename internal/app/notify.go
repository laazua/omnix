package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

func migrateNotificationSent(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS notification_sent (
		day TEXT NOT NULL,
		kind TEXT NOT NULL,
		sent_at TEXT NOT NULL,
		PRIMARY KEY(day, kind)
	);`)
	return err
}

type ExpiryBucket struct {
	Days  int
	Label string
	Items []Resource
}

type NotifyResult struct {
	Channel string `json:"channel"`
	Skipped bool   `json:"skipped"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func notificationEnabled() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv("OMNIX_NOTIFY_ENABLED")))
	return v == "1" || v == "true" || v == "yes"
}

func notificationHour() int {
	v := strings.TrimSpace(os.Getenv("OMNIX_NOTIFY_HOUR"))
	if v == "" {
		return 9
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 || n > 23 {
		return 9
	}
	return n
}

func notifyToday() string {
	return time.Now().Format("2006-01-02")
}

func notifyDatePlus(days int) string {
	return time.Now().AddDate(0, 0, days).Format("2006-01-02")
}

func listExpiryBuckets() ([]ExpiryBucket, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	buckets := []ExpiryBucket{{Days: 30, Label: "30天后到期"}, {Days: 7, Label: "7天后到期"}, {Days: 1, Label: "1天后到期"}}
	for i := range buckets {
		date := notifyDatePlus(buckets[i].Days)
		rows, err := db.Query(resourceSelect+" WHERE released_at='' AND expires_on=? ORDER BY department, name, id", date)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			r, err := scanResource(rows)
			if err != nil {
				rows.Close()
				return nil, err
			}
			buckets[i].Items = append(buckets[i].Items, r)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	return buckets, nil
}

func expirySummaryText(buckets []ExpiryBucket) string {
	var b strings.Builder
	b.WriteString("Omnix 资源到期提醒（" + notifyToday() + "）\n")
	total := 0
	for _, bucket := range buckets {
		if len(bucket.Items) == 0 {
			continue
		}
		total += len(bucket.Items)
		fmt.Fprintf(&b, "\n【%s】共 %d 项\n", bucket.Label, len(bucket.Items))
		for _, r := range bucket.Items {
			fmt.Fprintf(&b, "- %s | %s | %s/%s | 到期 %s\n", r.Name, r.Type, r.Owner, r.Department, r.ExpiresOn)
		}
	}
	if total == 0 {
		return ""
	}
	fmt.Fprintf(&b, "\n合计：%d 项\n", total)
	return b.String()
}

func hasNotificationSent(day, kind string) (bool, error) {
	db, err := open()
	if err != nil {
		return false, err
	}
	defer db.Close()
	var n int
	err = db.QueryRow(`SELECT COUNT(1) FROM notification_sent WHERE day=? AND kind=?`, day, kind).Scan(&n)
	return n > 0, err
}

func markNotificationSent(day, kind string) error {
	db, err := open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`INSERT OR IGNORE INTO notification_sent(day, kind, sent_at) VALUES(?,?,?)`, day, kind, now())
	return err
}

func sendWebhook(ctx context.Context, name, url, body string) NotifyResult {
	url = strings.TrimSpace(url)
	if url == "" {
		return NotifyResult{Channel: name, Skipped: true, Message: "未配置"}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBufferString(body))
	if err != nil {
		return NotifyResult{Channel: name, OK: false, Message: err.Error()}
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return NotifyResult{Channel: name, OK: false, Message: err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return NotifyResult{Channel: name, OK: false, Message: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}
	return NotifyResult{Channel: name, OK: true, Message: "已发送"}
}

func sendDingtalk(ctx context.Context, content string) NotifyResult {
	payload, _ := json.Marshal(map[string]any{"msgtype": "text", "text": map[string]any{"content": content}})
	return sendWebhook(ctx, "dingtalk", os.Getenv("OMNIX_DINGTALK_WEBHOOK"), string(payload))
}
func sendFeishu(ctx context.Context, content string) NotifyResult {
	payload, _ := json.Marshal(map[string]any{"msg_type": "text", "content": map[string]any{"text": content}})
	return sendWebhook(ctx, "feishu", os.Getenv("OMNIX_FEISHU_WEBHOOK"), string(payload))
}
func sendWecom(ctx context.Context, content string) NotifyResult {
	payload, _ := json.Marshal(map[string]any{"msgtype": "text", "text": map[string]any{"content": content}})
	return sendWebhook(ctx, "wecom", os.Getenv("OMNIX_WECOM_WEBHOOK"), string(payload))
}

func sendEmail(_ context.Context, content string) NotifyResult {
	host := strings.TrimSpace(os.Getenv("OMNIX_SMTP_HOST"))
	port := strings.TrimSpace(os.Getenv("OMNIX_SMTP_PORT"))
	from := strings.TrimSpace(os.Getenv("OMNIX_SMTP_FROM"))
	toRaw := strings.TrimSpace(os.Getenv("OMNIX_NOTIFY_EMAIL_TO"))
	user := strings.TrimSpace(os.Getenv("OMNIX_SMTP_USER"))
	pass := os.Getenv("OMNIX_SMTP_PASS")
	if host == "" || port == "" || from == "" || toRaw == "" {
		return NotifyResult{Channel: "email", Skipped: true, Message: "未配置"}
	}
	var to []string
	for _, p := range strings.Split(toRaw, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			to = append(to, p)
		}
	}
	if len(to) == 0 {
		return NotifyResult{Channel: "email", Skipped: true, Message: "未配置收件人"}
	}
	subject := "Omnix 资源到期提醒 " + notifyToday()
	msg := []byte("From: " + from + "\r\nTo: " + strings.Join(to, ",") + "\r\nSubject: " + subject + "\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + content)
	addr := host + ":" + port
	var auth smtp.Auth
	if user != "" {
		auth = smtp.PlainAuth("", user, pass, host)
	}
	if err := smtp.SendMail(addr, auth, from, to, msg); err != nil {
		return NotifyResult{Channel: "email", OK: false, Message: err.Error()}
	}
	return NotifyResult{Channel: "email", OK: true, Message: "已发送"}
}

func runExpiryNotification(force bool) ([]NotifyResult, string, error) {
	day := notifyToday()
	kind := "expiry_daily"
	if !force {
		sent, err := hasNotificationSent(day, kind)
		if err != nil {
			return nil, "", err
		}
		if sent {
			return nil, "今日已发送，跳过", nil
		}
	}
	buckets, err := listExpiryBuckets()
	if err != nil {
		return nil, "", err
	}
	text := expirySummaryText(buckets)
	if text == "" {
		return nil, "无到期资源，未发送", nil
	}
	ctx := context.Background()
	results := []NotifyResult{
		sendEmail(ctx, text),
		sendDingtalk(ctx, text),
		sendFeishu(ctx, text),
		sendWecom(ctx, text),
	}
	// mark sent if at least one channel attempted successfully or all were skipped/failed? mark when we produced a summary to avoid spam on partial success; manual/cron dedupe.
	if err := markNotificationSent(day, kind); err != nil {
		return results, "", err
	}
	return results, "已发送到期汇总", nil
}

func startExpiryNotificationScheduler() {
	if !notificationEnabled() {
		return
	}
	hour := notificationHour()
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			if now.Hour() != hour || now.Minute() != 0 {
				continue
			}
			results, msg, err := runExpiryNotification(false)
			if err != nil {
				log.Printf("expiry notify failed: %v", err)
				continue
			}
			log.Printf("expiry notify: %s %+v", msg, results)
		}
	}()
	log.Printf("expiry notification scheduler enabled: hour=%d", hour)
}
