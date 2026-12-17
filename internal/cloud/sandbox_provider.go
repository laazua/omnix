package cloud

import (
	"context"
	"fmt"
	"omnix/internal/domain"
	"os"
	"strings"
)

type SandboxProvider struct {
	name string
}

func (p SandboxProvider) Provider() string { return p.name }

func (p SandboxProvider) ListInstances(ctx context.Context, account domain.CloudAccount, region string) ([]CloudInstance, error) {
	region = strings.TrimSpace(region)
	if region == "" {
		return nil, fmt.Errorf("region 不能为空")
	}
	if strings.TrimSpace(account.Endpoint) != "" {
		return listInstancesFromEndpoint(ctx, account, p.name, region)
	}
	prefix := p.name
	switch p.name {
	case "aliyun":
		prefix = "ali"
	case "tencent":
		prefix = "tce"
	case "aws":
		prefix = "aws"
	}
	return []CloudInstance{
		{
			ExternalID: fmt.Sprintf("%s-%d-%s-001", prefix, account.ID, region),
			Name:       fmt.Sprintf("sb-%s-web-01", prefix),
			Spec:       sandboxSpec(p.name, 0),
			PublicIP:   sandboxIP(p.name, 1),
			PrivateIP:  sandboxIP(p.name, 101),
			Region:     region,
			Status:     "在用",
		},
		{
			ExternalID: fmt.Sprintf("%s-%d-%s-002", prefix, account.ID, region),
			Name:       fmt.Sprintf("sb-%s-worker-01", prefix),
			Spec:       sandboxSpec(p.name, 1),
			PublicIP:   "",
			PrivateIP:  sandboxIP(p.name, 102),
			Region:     region,
			Status:     "空闲",
		},
	}, nil
}

func sandboxSpec(provider string, idx int) string {
	specs := map[string][]string{
		"aliyun":  {"ecs.c7.large", "ecs.g7.xlarge"},
		"tencent": {"S5.MEDIUM4", "SA3.LARGE8"},
		"aws":     {"t3.large", "m6i.xlarge"},
	}
	v := specs[provider]
	if len(v) == 0 {
		return "2c4g"
	}
	return v[idx%len(v)]
}

func sandboxIP(provider string, n int) string {
	base := map[string]int{"aliyun": 10, "tencent": 20, "aws": 30}[provider]
	if base == 0 {
		base = 50
	}
	return fmt.Sprintf("10.%d.0.%d", base, n)
}

func NewSandboxProviderRegistry() *ProviderRegistry {
	return NewProviderRegistry(SandboxProvider{name: "aliyun"}, SandboxProvider{name: "tencent"}, SandboxProvider{name: "aws"})
}

func SandboxModeEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("OMNIX_CLOUD_MODE")), "sandbox")
}
