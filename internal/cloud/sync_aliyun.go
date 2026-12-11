package cloud

import (
	"context"
	"fmt"
	"log"
	"omnix/internal/store"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
)

type ECSInstance struct {
	InstanceID string
	Name       string
	Spec       string
	PublicIP   string
	PrivateIP  string
	Region     string
	Status     string
}

type ECSClient interface {
	DescribeInstances(region string) ([]ECSInstance, error)
}

type AliyunECSConfig struct {
	AccessKeyID     string
	AccessKeySecret string
	RegionID        string
}

func MapECSStatus(status string) string {
	switch strings.ToLower(status) {
	case "running":
		return "在用"
	case "stopped":
		return "空闲"
	default:
		return "维护中"
	}
}

func CloudInstanceToResourceData(provider string, inst CloudInstance) map[string]string {
	name := strings.TrimSpace(inst.Name)
	if name == "" {
		name = inst.ExternalID
	}
	status := strings.TrimSpace(inst.Status)
	if status == "" {
		status = "维护中"
	}
	return map[string]string{
		"name":        name,
		"type":        "云主机",
		"provider":    store.ProviderDisplayName(provider),
		"external_id": inst.ExternalID,
		"spec":        inst.Spec,
		"ip":          inst.PublicIP,
		"private_ip":  inst.PrivateIP,
		"region":      inst.Region,
		"status":      status,
		"owner":       "待分配",
		"department":  "未分配",
		"tags":        "[]",
	}
}

type SyncSummary struct {
	Total   int
	Created int
	Updated int
	Failed  int
	Errors  []string
}

func (s SyncSummary) Message() string {
	msg := fmt.Sprintf("同步完成: 总数 %d, 新增 %d, 更新 %d, 失败 %d", s.Total, s.Created, s.Updated, s.Failed)
	if len(s.Errors) > 0 {
		msg += "; " + strings.Join(s.Errors, "; ")
	}
	return msg
}

type AliyunSDKClient struct {
	cfg AliyunECSConfig
}

func (c AliyunSDKClient) DescribeInstances(region string) ([]ECSInstance, error) {
	client, err := ecs.NewClientWithAccessKey(region, c.cfg.AccessKeyID, c.cfg.AccessKeySecret)
	if err != nil {
		return nil, err
	}
	var out []ECSInstance
	page := 1
	for {
		req := ecs.CreateDescribeInstancesRequest()
		req.Scheme = "https"
		req.RegionId = region
		req.PageNumber = requests.NewInteger(page)
		req.PageSize = requests.NewInteger(100)
		resp, err := client.DescribeInstances(req)
		if err != nil {
			return nil, err
		}
		for _, inst := range resp.Instances.Instance {
			out = append(out, ECSInstance{
				InstanceID: inst.InstanceId,
				Name:       inst.InstanceName,
				Spec:       inst.InstanceType,
				PublicIP:   firstIP(inst.PublicIpAddress.IpAddress),
				PrivateIP:  firstVPCPrivateIP(inst),
				Region:     inst.RegionId,
				Status:     inst.Status,
			})
		}
		if len(out) >= resp.TotalCount || len(resp.Instances.Instance) == 0 {
			break
		}
		page++
	}
	return out, nil
}

func firstIP(ips []string) string {
	if len(ips) > 0 {
		return ips[0]
	}
	return ""
}

func firstVPCPrivateIP(inst ecs.Instance) string {
	if len(inst.VpcAttributes.PrivateIpAddress.IpAddress) > 0 {
		return inst.VpcAttributes.PrivateIpAddress.IpAddress[0]
	}
	if len(inst.InnerIpAddress.IpAddress) > 0 {
		return inst.InnerIpAddress.IpAddress[0]
	}
	return ""
}

type SyncStatus struct {
	At      time.Time
	OK      bool
	Message string
	Source  string
}

type Syncer struct {
	mu       sync.Mutex
	registry *ProviderRegistry
	last     SyncStatus
	hasLast  bool
}

func NewSyncerWithRegistry(reg *ProviderRegistry) *Syncer {
	return &Syncer{registry: reg}
}

func NewSyncer() *Syncer {
	return &Syncer{registry: DefaultProviderRegistry()}
}

func (s *Syncer) Sync(source string) (SyncSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if source == "" {
		source = "manual"
	}
	reg := s.registry
	if reg == nil {
		reg = DefaultProviderRegistry()
	}
	accounts, err := store.ListCloudAccounts()
	if err != nil {
		st := SyncStatus{At: time.Now(), OK: false, Message: err.Error(), Source: source}
		s.last, s.hasLast = st, true
		return SyncSummary{}, err
	}
	var sum SyncSummary
	for _, acc := range accounts {
		if !acc.Enabled {
			continue
		}
		items, errs := DiscoverAccountInstances(context.Background(), reg, acc)
		for _, e := range errs {
			sum.Failed++
			sum.Errors = append(sum.Errors, acc.Name+": "+e)
		}
		for _, inst := range items {
			sum.Total++
			if strings.TrimSpace(inst.ExternalID) == "" {
				sum.Failed++
				sum.Errors = append(sum.Errors, acc.Name+": 发现缺少实例ID的记录")
				continue
			}
			action, err := store.UpsertSyncedResourceForAccount(acc.ID, CloudInstanceToResourceData(acc.Provider, inst), "cloud-sync")
			if err != nil {
				sum.Failed++
				sum.Errors = append(sum.Errors, fmt.Sprintf("%s/%s: %v", acc.Name, inst.ExternalID, err))
				continue
			}
			switch action {
			case "created":
				sum.Created++
			case "updated":
				sum.Updated++
			}
		}
	}
	if len(sum.Errors) > 5 {
		sum.Errors = append(sum.Errors[:5], fmt.Sprintf("...还有 %d 条错误", len(sum.Errors)-5))
	}
	st := SyncStatus{At: time.Now(), OK: true, Message: sum.Message(), Source: source}
	s.last, s.hasLast = st, true
	return sum, nil
}

func (s *Syncer) LastStatus() (SyncStatus, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last, s.hasLast
}

func CloudSyncInterval() time.Duration {
	v := strings.TrimSpace(os.Getenv("OMNIX_CLOUD_SYNC_INTERVAL_MINUTES"))
	if v == "" {
		v = strings.TrimSpace(os.Getenv("OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES"))
	}
	if v == "" {
		return 30 * time.Minute
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		log.Printf("无效 OMNIX_CLOUD_SYNC_INTERVAL_MINUTES=%q，使用默认 30", v)
		return 30 * time.Minute
	}
	return time.Duration(n) * time.Minute
}

func StartCloudSyncScheduler(syncer *Syncer, interval time.Duration) {
	if interval <= 0 || syncer == nil {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			sum, err := syncer.Sync("scheduled")
			if err != nil {
				log.Printf("cloud sync failed: %v", err)
				continue
			}
			log.Printf("cloud sync: %s", sum.Message())
		}
	}()
	log.Printf("cloud sync scheduler enabled: every %s", interval)
}
