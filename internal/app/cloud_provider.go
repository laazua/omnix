package app

import (
	"context"
	"fmt"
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
	ListInstances(ctx context.Context, account CloudAccount, region string) ([]CloudInstance, error)
}

type providerRegistry struct {
	items map[string]CloudProvider
}

func newProviderRegistry(providers ...CloudProvider) *providerRegistry {
	r := &providerRegistry{items: map[string]CloudProvider{}}
	for _, p := range providers {
		r.items[p.Provider()] = p
	}
	return r
}

func (r *providerRegistry) Get(name string) (CloudProvider, error) {
	p, ok := r.items[name]
	if !ok {
		return nil, fmt.Errorf("未实现的云厂商适配器: %s", name)
	}
	return p, nil
}

func defaultProviderRegistry() *providerRegistry {
	return newProviderRegistry(AliyunProvider{}, TencentProvider{}, AWSProvider{})
}

type AliyunProvider struct{}

func (AliyunProvider) Provider() string { return "aliyun" }

func (AliyunProvider) ListInstances(_ context.Context, account CloudAccount, region string) ([]CloudInstance, error) {
	secret, err := getCloudAccountSecret(account.ID)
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
			Status:     mapECSStatus(it.Status),
			CreatedAt:  "",
		})
	}
	return out, nil
}

func discoverAccountInstances(ctx context.Context, reg *providerRegistry, account CloudAccount) ([]CloudInstance, []string) {
	var errs []string
	provider, err := reg.Get(account.Provider)
	if err != nil {
		return nil, []string{err.Error()}
	}
	var all []CloudInstance
	for _, region := range normalizeRegions(account.Regions) {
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
func (a CloudAccount) RegionsValue() []string { return normalizeRegions(a.Regions) }

func cloudAccountNow() string { return time.Now().UTC().Format(time.RFC3339) }
