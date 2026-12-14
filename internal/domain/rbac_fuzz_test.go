package domain

import (
	"strings"
	"testing"
)

func FuzzValidatePermissionCode(f *testing.F) {
	for _, s := range []string{"home", "system.users", "a-b_c", "", " ", "1abc", "系统", "a b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, code string) {
		err := ValidatePermissionCode(code)
		if err == nil {
			if !permissionCodeRe.MatchString(strings.TrimSpace(code)) {
				t.Fatalf("accepted invalid code %q", code)
			}
			return
		}
		if _, ok := err.(*ValidationError); !ok {
			t.Fatalf("unexpected error type %T", err)
		}
	})
}
