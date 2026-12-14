package cloud

import (
	"context"
	"fmt"
	"omnix/internal/domain"
	"omnix/internal/store"
	"strings"
	"time"
)

type CloudInstance struct {
	ExternalID string
	Name       string
	Spec       string
	PublicIP   string
	PrivateIP  string
	Region     string
	Status     string
	CreatedAt  string
}

type CloudProvider interface {
	Provider() string
	ListInstances(ctx context.Context, account domain.CloudAccount, region string) ([]CloudInstance, error)
}

type ProviderRegistry struct {
	items map[string]CloudProvider
}

func NewProviderRegistry(providers ...CloudProvider) *ProviderRegistry {
	r := &ProviderRegistry{items: map[string]CloudProvider{}}
	for _, p := range providers {
		r.items[p.Provider()] = p
	}
	return r
}

func (r *ProviderRegistry) Get(name string) (CloudProvider, error) {
	p, ok := r.items[name]
	if !ok {
		return nil, fmt.Errorf("未实现的云厂商适配器: %s", name)
	}
	return p, nil
}

func DefaultProviderRegistry() *ProviderRegistry {
	return NewProviderRegistry(AliyunProvider{}, TencentProvider{}, AWSProvider{})
}

type AliyunProvider struct{}

func (AliyunProvider) Provider() string { return "aliyun" }

func (AliyunProvider) ListInstances(ctx context.Context, account domain.CloudAccount, region string) ([]CloudInstance, error) {
	if strings.TrimSpace(account.Endpoint) != "" {
		return listInstancesFromEndpoint(ctx, account, "aliyun", region)
	}
	secret, err := store.GetCloudAccountSecret(account.ID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(account.AccessKeyID) == "" || strings.TrimSpace(secret) == "" {
		return nil, fmt.Errorf("云账号凭证不完整")
	}
	client := AliyunSDKClient{cfg: AliyunECSConfig{AccessKeyID: account.AccessKeyID, AccessKeySecret: secret, RegionID: region}}
	items, err := client.DescribeInstances(region)
	if err != nil {
		return nil, err
	}
	out := make([]CloudInstance, 0, len(items))
	for _, it := range items {
		out = append(out, CloudInstance{
			ExternalID: it.InstanceID,
			Name:       it.Name,
			Spec:       it.Spec,
			PublicIP:   it.PublicIP,
			PrivateIP:  it.PrivateIP,
			Region:     it.Region,
			Status:     MapECSStatus(it.Status),
			CreatedAt:  "",
		})
	}
	return out, nil
}

func DiscoverAccountInstances(ctx context.Context, reg *ProviderRegistry, account domain.CloudAccount) ([]CloudInstance, []string) {
	var errs []string
	provider, err := reg.Get(account.Provider)
	if err != nil {
		return nil, []string{err.Error()}
	}
	var all []CloudInstance
	for _, region := range store.NormalizeRegions(account.Regions) {
		items, err := provider.ListInstances(ctx, account, region)
		if err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", region, err))
			continue
		}
		all = append(all, items...)
	}
	return all, errs
}

// helper for future sync (change 4)

func cloudAccountNow() string { return time.Now().UTC().Format(time.RFC3339) }
