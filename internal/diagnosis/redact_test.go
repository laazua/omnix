package diagnosis

import (
	"strings"
	"testing"
)

func TestRedactSensitive(t *testing.T) {
	input := strings.Join([]string{
		"password=test-only-pw",
		`{"token": "test-token-123", "api_key": "test-key"}`,
		"Authorization: Bearer test-bearer-value",
		"postgres://app:test-url-pass@db:5432/app",
		"AKIAABCDEFGHIJKLMNOP",
		"sk-abcdefghijklmnopqrstuvwxyz",
		"-----BEGIN OPENSSH PRIVATE KEY-----",
		"fake-private-key-body",
		"-----END OPENSSH PRIVATE KEY-----",
		"CrashLoopBackOff pod crash",
	}, "\n")
	got := redactSensitive(input)
	for _, leaked := range []string{
		"test-only-pw", "test-token-123", "test-key", "test-bearer-value",
		"test-url-pass", "AKIAABCDEFGHIJKLMNOP", "sk-abcdefghijklmnopqrstuvwxyz",
		"fake-private-key-body",
	} {
		if strings.Contains(got, leaked) {
			t.Fatalf("leaked %q in %q", leaked, got)
		}
	}
	if !strings.Contains(got, "CrashLoopBackOff pod crash") {
		t.Fatalf("non-sensitive output changed: %q", got)
	}
	if !strings.Contains(got, "password=[REDACTED]") || !strings.Contains(got, "[REDACTED PRIVATE KEY]") {
		t.Fatalf("missing redaction markers: %q", got)
	}
}

func TestBuildPromptRedactsBeforeModel(t *testing.T) {
	msgs := BuildPrompt(
		"symptom password=test-symptom-secret",
		[]EvidenceItem{{
			Name:   "logs",
			Cmd:    "tail -n 1",
			Output: "secret=test-evidence-secret",
			Error:  "token=test-error-token",
		}},
		"node-1 (10.0.0.1)",
	)
	content := msgs[1].Content
	for _, leaked := range []string{"test-symptom-secret", "test-evidence-secret", "test-error-token"} {
		if strings.Contains(content, leaked) {
			t.Fatalf("leaked %q in prompt: %s", leaked, content)
		}
	}
	if !strings.Contains(content, "node-1 (10.0.0.1)") {
		t.Fatalf("resource context missing: %s", content)
	}
}
