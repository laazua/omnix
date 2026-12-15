package cloud

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"omnix/internal/domain"
	"omnix/internal/store"
	"strings"
	"time"
)

type endpointInstance struct {
	ExternalID string `json:"external_id"`
	Name       string `json:"name"`
	Spec       string `json:"spec"`
	PublicIP   string `json:"public_ip"`
	PrivateIP  string `json:"private_ip"`
	Region     string `json:"region"`
	Status     string `json:"status"`
}

const maxEndpointResponseBytes = 1 << 20 // 1 MiB

func listInstancesFromEndpoint(ctx context.Context, account domain.CloudAccount, provider, region string) ([]CloudInstance, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(account.Endpoint), "/")
	if endpoint == "" {
		return nil, fmt.Errorf("endpoint 为空")
	}
	if err := store.ValidateCloudEndpoint(endpoint); err != nil {
		return nil, err
	}
	u, err := url.Parse(endpoint + "/mock/" + provider + "/instances")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("region", region)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mock api 状态码 %d", resp.StatusCode)
	}
	var payload struct {
		Items []endpointInstance `json:"items"`
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxEndpointResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxEndpointResponseBytes {
		return nil, fmt.Errorf("endpoint 响应超过限制")
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	out := make([]CloudInstance, 0, len(payload.Items))
	for _, it := range payload.Items {
		status := strings.TrimSpace(it.Status)
		if status == "" {
			status = "维护中"
		}
		out = append(out, CloudInstance{
			ExternalID: it.ExternalID,
			Name:       it.Name,
			Spec:       it.Spec,
			PublicIP:   it.PublicIP,
			PrivateIP:  it.PrivateIP,
			Region:     it.Region,
			Status:     status,
		})
	}
	return out, nil
}
