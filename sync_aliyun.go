package main

import (
	"fmt"
	"log"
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

func aliyunConfigFromEnv() (AliyunECSConfig, error) {
	cfg := AliyunECSConfig{
		AccessKeyID:     strings.TrimSpace(os.Getenv("ALIBABA_CLOUD_ACCESS_KEY_ID")),
		AccessKeySecret: strings.TrimSpace(os.Getenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET")),
		RegionID:        strings.TrimSpace(os.Getenv("ALIBABA_CLOUD_REGION_ID")),
	}
	var missing []string
	if cfg.AccessKeyID == "" {
		missing = append(missing, "ALIBABA_CLOUD_ACCESS_KEY_ID")
	}
	if cfg.AccessKeySecret == "" {
		missing = append(missing, "ALIBABA_CLOUD_ACCESS_KEY_SECRET")
	}
	if cfg.RegionID == "" {
		missing = append(missing, "ALIBABA_CLOUD_REGION_ID")
	}
	if len(missing) > 0 {
		return cfg, fmt.Errorf("缺少阿里云配置: %s", strings.Join(missing, ", "))
	}
	return cfg, nil
}

func aliyunSyncInterval() time.Duration {
	v := strings.TrimSpace(os.Getenv("OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES"))
	if v == "" {
		return 30 * time.Minute
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		log.Printf("无效 OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES=%q，使用默认 30", v)
		return 30 * time.Minute
	}
	return time.Duration(n) * time.Minute
}

func mapECSStatus(status string) string {
	switch strings.ToLower(status) {
	case "running":
		return "在用"
	case "stopped":
		return "空闲"
	default:
		return "维护中"
	}
}

func ecsToResourceData(inst ECSInstance) map[string]string {
	name := strings.TrimSpace(inst.Name)
	if name == "" {
		name = inst.InstanceID
	}
	return map[string]string{
		"name":        name,
		"type":        "云主机",
		"provider":    "阿里云",
		"external_id": inst.InstanceID,
		"spec":        inst.Spec,
		"ip":          inst.PublicIP,
		"private_ip":  inst.PrivateIP,
		"region":      inst.Region,
		"status":      mapECSStatus(inst.Status),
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

func syncECSResources(client ECSClient, region string) (SyncSummary, error) {
	instances, err := client.DescribeInstances(region)
	if err != nil {
		return SyncSummary{}, err
	}
	var sum SyncSummary
	sum.Total = len(instances)
	for _, inst := range instances {
		if strings.TrimSpace(inst.InstanceID) == "" {
			sum.Failed++
			sum.Errors = append(sum.Errors, "发现缺少实例ID的记录")
			continue
		}
		action, err := upsertSyncedResource(ecsToResourceData(inst), "aliyun-sync")
		if err != nil {
			sum.Failed++
			sum.Errors = append(sum.Errors, fmt.Sprintf("%s: %v", inst.InstanceID, err))
			continue
		}
		switch action {
		case "created":
			sum.Created++
		case "updated":
			sum.Updated++
		}
	}
	if len(sum.Errors) > 5 {
		sum.Errors = append(sum.Errors[:5], fmt.Sprintf("...还有 %d 条错误", len(sum.Errors)-5))
	}
	return sum, nil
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
	mu      sync.Mutex
	client  ECSClient
	region  string
	cfgErr  error
	last    SyncStatus
	hasLast bool
}

func NewSyncerFromEnv() *Syncer {
	cfg, err := aliyunConfigFromEnv()
	if err != nil {
		return &Syncer{cfgErr: err}
	}
	return &Syncer{client: AliyunSDKClient{cfg: cfg}, region: cfg.RegionID}
}

func (s *Syncer) Sync(source string) (SyncSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if source == "" {
		source = "manual"
	}
	if s.cfgErr != nil {
		st := SyncStatus{At: time.Now(), OK: false, Message: s.cfgErr.Error(), Source: source}
		s.last = st
		s.hasLast = true
		return SyncSummary{}, s.cfgErr
	}
	sum, err := syncECSResources(s.client, s.region)
	st := SyncStatus{At: time.Now(), Source: source}
	if err != nil {
		st.OK = false
		st.Message = err.Error()
	} else {
		st.OK = true
		st.Message = sum.Message()
	}
	s.last = st
	s.hasLast = true
	return sum, err
}

func (s *Syncer) LastStatus() (SyncStatus, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last, s.hasLast
}

func startAliyunSyncScheduler(syncer *Syncer, interval time.Duration) {
	if interval <= 0 || syncer == nil || syncer.cfgErr != nil {
		if syncer != nil && syncer.cfgErr != nil {
			log.Printf("aliyun ecs sync scheduler disabled: %v", syncer.cfgErr)
		}
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			sum, err := syncer.Sync("scheduled")
			if err != nil {
				log.Printf("aliyun ecs sync failed: %v", err)
				continue
			}
			log.Printf("aliyun ecs sync: %s", sum.Message())
		}
	}()
	log.Printf("aliyun ecs sync scheduler enabled: every %s", interval)
}
