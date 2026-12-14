package releaseexec

import "testing"

func TestSafeNameAllowsCommonPlaybookPaths(t *testing.T) {
	valid := []string{"/srv/playbooks/deploy.yml", "./deploy.yml", "deploy.yml", "/opt/roles/app/site.yaml", "registry.example.com/app"}
	for _, v := range valid {
		if !safeName.MatchString(v) {
			t.Fatalf("should allow %q", v)
		}
	}
	invalid := []string{"", " bad", "a;rm -rf /", "$(x)", "a|b"}
	for _, v := range invalid {
		if v != "" && safeName.MatchString(v) {
			t.Fatalf("should reject %q", v)
		}
	}
}
