package httpapi

import "testing"

func TestDiagnosisRunValidation(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	// missing symptom
	resp, body := env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": 1, "symptom": ""})
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// missing connection
	resp, body = env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": 999, "symptom": "pod crash"})
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}
