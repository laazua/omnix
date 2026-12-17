package diagnosis

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

func TestBuildPrompt(t *testing.T) {
	msgs := BuildPrompt("pod crash", []EvidenceItem{{Name: "pods", Cmd: "kubectl get pods", Output: "CrashLoopBackOff"}}, "")
	if len(msgs) != 2 || !strings.Contains(msgs[1].Content, "pod crash") {
		t.Fatalf("msgs=%v", msgs)
	}
}

func TestBuildPromptWithResourceContext(t *testing.T) {
	msgs := BuildPrompt("pod crash", nil, "node-1 (10.0.0.1)")
	if !strings.Contains(msgs[1].Content, "目标资源：node-1 (10.0.0.1)") {
		t.Fatalf("msgs=%v", msgs)
	}
	msgs = BuildPrompt("pod crash", nil, "")
	if strings.Contains(msgs[1].Content, "目标资源：") {
		t.Fatalf("unexpected resource context: %v", msgs)
	}
}

func TestCollectK8sMissingConfig(t *testing.T) {
	items := CollectK8s(context.Background(), K8sConfig{})
	if len(items) != 1 || items[0].Error == "" {
		t.Fatalf("items=%v", items)
	}
}

func TestCollectK8sRunsWhitelistedCommands(t *testing.T) {
	old := execCommandContext
	defer func() { execCommandContext = old }()
	var seen []string
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		seen = append(seen, name+" "+strings.Join(args, " "))
		return exec.CommandContext(ctx, "sh", "-c", "echo ok")
	}
	items := CollectK8s(context.Background(), K8sConfig{Kubeconfig: "apiVersion: v1\nkind: Config\n"})
	if len(items) == 0 || len(seen) == 0 {
		t.Fatalf("items=%v seen=%v", items, seen)
	}
	for _, s := range seen {
		if strings.Contains(s, "delete") || strings.Contains(s, "apply") {
			t.Fatalf("unexpected command: %s", s)
		}
	}
}

func TestTruncateOutput(t *testing.T) {
	s := truncateOutput(strings.Repeat("a", 20), 10)
	if !strings.Contains(s, "truncated") {
		t.Fatalf("s=%q", s)
	}
}
