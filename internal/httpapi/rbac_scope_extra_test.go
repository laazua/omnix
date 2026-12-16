package httpapi

import "testing"

func TestMissingPermissions(t *testing.T) {
	if got := missingPermissions([]string{"a", "b"}, []string{"a", "b", "c"}); len(got) != 0 {
		t.Fatalf("unexpected missing: %v", got)
	}
	got := missingPermissions([]string{"a", "x", "x"}, []string{"a"})
	if len(got) != 1 || got[0] != "x" {
		t.Fatalf("got=%v", got)
	}
	if got := missingPermissions(nil, nil); len(got) != 0 {
		t.Fatalf("nil case: %v", got)
	}
}

func FuzzMissingPermissions(f *testing.F) {
	f.Add("a,b", "a,b,c")
	f.Add("", "")
	f.Add("system.permissions", "system.users")
	f.Fuzz(func(t *testing.T, target, allowed string) {
		// should not panic
		_ = missingPermissions(splitCSV(target), splitCSV(allowed))
	})
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	cur := ""
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(s[i])
	}
	out = append(out, cur)
	return out
}

func BenchmarkMissingPermissions(b *testing.B) {
	target := []string{"resource.list", "resource.manage", "system.users", "release.tasks"}
	allowed := []string{"resource.list", "resource.manage", "system.users", "system.roles", "release.tasks", "system.credentials"}
	for i := 0; i < b.N; i++ {
		_ = missingPermissions(target, allowed)
	}
}
