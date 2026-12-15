package httpapi

import "testing"

func TestValidateSessionSecret(t *testing.T) {
	orig := sessionSecret
	t.Cleanup(func() { sessionSecret = orig })

	tests := []struct {
		name    string
		secret  string
		wantErr bool
	}{
		{name: "default", secret: defaultSessionSecret, wantErr: true},
		{name: "empty", secret: "", wantErr: true},
		{name: "blank", secret: "   ", wantErr: true},
		{name: "explicit", secret: "strong-random-secret", wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessionSecret = tt.secret
			err := ValidateSessionSecret()
			if tt.wantErr && err == nil {
				t.Fatalf("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestLoadSessionSecretFromEnv(t *testing.T) {
	orig := sessionSecret
	t.Cleanup(func() { sessionSecret = orig })

	t.Setenv("OMNIX_SECRET", "from-env-secret")
	LoadSessionSecretFromEnv()
	if sessionSecret != "from-env-secret" {
		t.Fatalf("secret=%q", sessionSecret)
	}
}
