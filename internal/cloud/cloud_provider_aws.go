package cloud

import (
	"context"
	"fmt"
	"omnix/internal/domain"
	"omnix/internal/store"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type AWSProvider struct {
	describe func(ctx context.Context, accessKeyID, secret, region string) ([]CloudInstance, error)
}

func (AWSProvider) Provider() string { return "aws" }

func (p AWSProvider) ListInstances(ctx context.Context, account domain.CloudAccount, region string) ([]CloudInstance, error) {
	if strings.TrimSpace(account.Endpoint) != "" {
		return listInstancesFromEndpoint(ctx, account, "aws", region)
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
		fn = describeAWSEC2Instances
	}
	items, err := fn(ctx, account.AccessKeyID, secret, region)
	if err != nil {
		return nil, fmt.Errorf("aws %s: %w", region, err)
	}
	return items, nil
}

func describeAWSEC2Instances(ctx context.Context, accessKeyID, secret, region string) ([]CloudInstance, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKeyID, secret, "")),
	)
	if err != nil {
		return nil, err
	}
	client := ec2.NewFromConfig(cfg)
	var out []CloudInstance
	p := ec2.NewDescribeInstancesPaginator(client, &ec2.DescribeInstancesInput{})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, res := range page.Reservations {
			for _, inst := range res.Instances {
				out = append(out, NormalizeAWSInstance(inst, region))
			}
		}
	}
	return out, nil
}

func NormalizeAWSInstance(inst ec2types.Instance, region string) CloudInstance {
	name := aws.ToString(inst.InstanceId)
	for _, tag := range inst.Tags {
		if aws.ToString(tag.Key) == "Name" && strings.TrimSpace(aws.ToString(tag.Value)) != "" {
			name = aws.ToString(tag.Value)
			break
		}
	}
	status := ""
	if inst.State != nil {
		status = string(inst.State.Name)
	}
	return CloudInstance{
		ExternalID: aws.ToString(inst.InstanceId),
		Name:       name,
		Spec:       string(inst.InstanceType),
		PublicIP:   aws.ToString(inst.PublicIpAddress),
		PrivateIP:  aws.ToString(inst.PrivateIpAddress),
		Region:     region,
		Status:     MapAWSStatus(status),
		CreatedAt:  "",
	}
}

func MapAWSStatus(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "running":
		return "在用"
	case "stopped":
		return "空闲"
	default:
		return "维护中"
	}
}
