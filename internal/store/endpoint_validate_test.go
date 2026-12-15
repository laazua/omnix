package store

import "testing"

func TestValidateCloudEndpoint(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "")
	valid := []string{
		"",
		"http://8.8.8.8:9000",
		"https://203.0.113.10/api",
	}
	for _, v := range valid {
		if err := ValidateCloudEndpoint(v); err != nil {
			t.Fatalf("valid %q: %v", v, err)
		}
	}

	invalid := []string{
		"ftp://example.com",
		"http://127.0.0.1:8080",
		"http://localhost:8080",
		"http://10.0.0.1",
		"http://169.254.169.254/latest/meta-data",
		"http://[::1]/",
		"http://user:pass@example.com",
	}
	for _, v := range invalid {
		if err := ValidateCloudEndpoint(v); err == nil {
			t.Fatalf("expected invalid: %q", v)
		}
	}
}

func TestValidateCloudEndpointSandboxModeAllowsLocal(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	if err := ValidateCloudEndpoint("http://127.0.0.1:8793"); err != nil {
		t.Fatalf("sandbox local should be allowed: %v", err)
	}
	// metadata still blocked
	if err := ValidateCloudEndpoint("http://169.254.169.254/latest/meta-data"); err == nil {
		t.Fatal("metadata should be blocked even in sandbox mode")
	}
}
