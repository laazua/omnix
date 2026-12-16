package releaseexec

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidatePlaybookName(t *testing.T) {
	valid := []string{"deploy.yml", "a-b_c.yaml", "A1.yml"}
	for _, n := range valid {
		if err := ValidatePlaybookName(n); err != nil {
			t.Fatalf("valid %q: %v", n, err)
		}
	}
	invalid := []string{"", "../x.yml", "/tmp/x.yml", "x.txt", "a/b.yml", "..\\x.yml", "x"}
	for _, n := range invalid {
		if err := ValidatePlaybookName(n); err == nil {
			t.Fatalf("expected invalid: %q", n)
		}
	}
}

func TestSaveListReadPlaybook(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OMNIX_PLAYBOOK_DIR", dir)
	if err := SavePlaybook("deploy.yml", "- hosts: all\n  tasks: []\n"); err != nil {
		t.Fatal(err)
	}
	list, err := ListPlaybooks()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "deploy.yml" {
		t.Fatalf("list=%+v", list)
	}
	got, err := ReadPlaybook("deploy.yml")
	if err != nil {
		t.Fatal(err)
	}
	if got == "" {
		t.Fatal("empty")
	}
}

func TestSavePlaybookRejectsBadInput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OMNIX_PLAYBOOK_DIR", dir)
	if err := SavePlaybook("../x.yml", "- hosts: all\n"); err == nil {
		t.Fatal("expected error")
	}
	if err := SavePlaybook("x.yml", ":\n  - bad"); err == nil {
		t.Fatal("expected error")
	}
	if err := SavePlaybook("x.yml", ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestResolvePlaybookPathStaysInDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OMNIX_PLAYBOOK_DIR", dir)
	p, err := ResolvePlaybookPath("a.yml")
	if err != nil {
		t.Fatal(err)
	}
	absDir, _ := filepath.Abs(dir)
	if filepath.Dir(p) != absDir {
		t.Fatalf("p=%s dir=%s", p, absDir)
	}
	if _, err := os.Stat(filepath.Dir(p)); err != nil {
		t.Fatal(err)
	}
}
