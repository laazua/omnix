package store

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

func cloudSandboxModeEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(EnvOr("OMNIX_CLOUD_MODE", "")), "sandbox")
}

// ValidateCloudEndpoint validates an optional cloud endpoint. Empty is allowed.
func ValidateCloudEndpoint(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("endpoint 无效")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("endpoint 必须以 http:// 或 https:// 开头")
	}
	if u.Host == "" || u.User != nil {
		return fmt.Errorf("endpoint 无效")
	}
	host := strings.TrimSpace(u.Hostname())
	if host == "" {
		return fmt.Errorf("endpoint 无效")
	}
	lower := strings.ToLower(host)
	if lower == "localhost" || strings.HasSuffix(lower, ".localhost") || strings.HasSuffix(lower, ".local") {
		if cloudSandboxModeEnabled() {
			return nil
		}
		return fmt.Errorf("endpoint 不允许指向本地地址")
	}
	ip := net.ParseIP(host)
	if ip != nil {
		if err := validateEndpointIP(ip); err != nil {
			return err
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return fmt.Errorf("endpoint 主机名无法解析")
	}
	for _, item := range ips {
		if err := validateEndpointIP(item.IP); err != nil {
			return err
		}
	}
	return nil
}

func validateEndpointIP(ip net.IP) error {
	if ip == nil {
		return fmt.Errorf("endpoint 地址无效")
	}
	if cloudSandboxModeEnabled() {
		// 沙盒模式为显式本地开发开关；仍阻断元数据链路本地地址。
		if isMetadataIP(ip) {
			return fmt.Errorf("endpoint 不允许指向元数据地址")
		}
		return nil
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return fmt.Errorf("endpoint 不允许指向本地或内网地址")
	}
	if isMetadataIP(ip) {
		return fmt.Errorf("endpoint 不允许指向元数据地址")
	}
	return nil
}

func isMetadataIP(ip net.IP) bool {
	v4 := ip.To4()
	if v4 == nil {
		return false
	}
	// 169.254.169.254 (cloud metadata) and 100.100.100.200 (Alibaba metadata)
	return (v4[0] == 169 && v4[1] == 254 && v4[2] == 169 && v4[3] == 254) ||
		(v4[0] == 100 && v4[1] == 100 && v4[2] == 100 && v4[3] == 200)
}
