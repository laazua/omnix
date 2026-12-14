package cloud

import (
	"context"
	"fmt"
	"omnix/internal/domain"
	"omnix/internal/store"
	"strings"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	cvm "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cvm/v20170312"
)

type TencentProvider struct {
	describe func(secretID, secretKey, region string) ([]CloudInstance, error)
}

func (TencentProvider) Provider() string { return "tencent" }

func (p TencentProvider) ListInstances(ctx context.Context, account domain.CloudAccount, region string) ([]CloudInstance, error) {
	if strings.TrimSpace(account.Endpoint) != "" {
		return listInstancesFromEndpoint(ctx, account, "tencent", region)
	}
	secret, err := store.GetCloudAccountSecret(account.ID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(account.AccessKeyID) == "" || strings.TrimSpace(secret) == "" {
		return nil, fmt.Errorf("云账号凭证不完整")
	}
	fn := p.describe
	if fn == nil {
		fn = describeTencentCVMInstances
	}
	items, err := fn(account.AccessKeyID, secret, region)
	if err != nil {
		return nil, fmt.Errorf("tencent %s: %w", region, err)
	}
	return items, nil
}

func describeTencentCVMInstances(secretID, secretKey, region string) ([]CloudInstance, error) {
	cred := common.NewCredential(secretID, secretKey)
	cpf := profile.NewClientProfile()
	client, err := cvm.NewClient(cred, region, cpf)
	if err != nil {
		return nil, err
	}
	var out []CloudInstance
	var offset int64
	limit := int64(100)
	for {
		req := cvm.NewDescribeInstancesRequest()
		req.Offset = common.Int64Ptr(offset)
		req.Limit = common.Int64Ptr(limit)
		resp, err := client.DescribeInstances(req)
		if err != nil {
			return nil, err
		}
		if resp.Response == nil {
			break
		}
		for _, inst := range resp.Response.InstanceSet {
			out = append(out, NormalizeTencentInstance(inst, region))
		}
		total := int64(0)
		if resp.Response.TotalCount != nil {
			total = *resp.Response.TotalCount
		}
		offset += int64(len(resp.Response.InstanceSet))
		if offset >= total || len(resp.Response.InstanceSet) == 0 {
			break
		}
	}
	return out, nil
}

func NormalizeTencentInstance(inst *cvm.Instance, region string) CloudInstance {
	if inst == nil {
		return CloudInstance{Region: region, Status: MapTencentStatus("")}
	}
	name := derefString(inst.InstanceName)
	if name == "" {
		name = derefString(inst.InstanceId)
	}
	privateIP := ""
	if len(inst.PrivateIpAddresses) > 0 {
		privateIP = derefString(inst.PrivateIpAddresses[0])
	}
	publicIP := ""
	if len(inst.PublicIpAddresses) > 0 {
		publicIP = derefString(inst.PublicIpAddresses[0])
	}
	return CloudInstance{
		ExternalID: derefString(inst.InstanceId),
		Name:       name,
		Spec:       derefString(inst.InstanceType),
		PublicIP:   publicIP,
		PrivateIP:  privateIP,
		Region:     region,
		Status:     MapTencentStatus(derefString(inst.InstanceState)),
		CreatedAt:  derefString(inst.CreatedTime),
	}
}

func MapTencentStatus(s string) string {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "RUNNING":
		return "在用"
	case "STOPPED":
		return "空闲"
	default:
		return "维护中"
	}
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
