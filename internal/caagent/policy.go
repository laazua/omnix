package caagent

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type SignPolicy struct {
	AllowedModes      []string `json:"allowed_modes"`
	AllowedPrincipals []string `json:"allowed_principals"`
	MaxTTLSeconds     int      `json:"max_ttl_seconds"`
	AllowedRequesters []string `json:"allowed_requesters,omitempty"`
}

func LoadSignPolicy(path string) (*SignPolicy, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p SignPolicy
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, fmt.Errorf("invalid policy json: %w", err)
	}
	if len(p.AllowedModes) == 0 || len(p.AllowedPrincipals) == 0 || p.MaxTTLSeconds <= 0 {
		return nil, fmt.Errorf("invalid policy: allowed_modes/allowed_principals/max_ttl_seconds required")
	}
	for _, m := range p.AllowedModes {
		if m != "user" && m != "host" {
			return nil, fmt.Errorf("invalid policy mode: %s", m)
		}
	}
	return &p, nil
}

func (p *SignPolicy) Allow(req SignRequest, requester string) error {
	if p == nil {
		return fmt.Errorf("policy required")
	}
	if !contains(p.AllowedModes, req.Mode) {
		return fmt.Errorf("mode not allowed")
	}
	if req.TTLSeconds <= 0 || req.TTLSeconds > p.MaxTTLSeconds {
		return fmt.Errorf("ttl not allowed")
	}
	if len(req.Principals) == 0 {
		return fmt.Errorf("principals required")
	}
	for _, principal := range req.Principals {
		if !matchPrincipal(p.AllowedPrincipals, principal) {
			return fmt.Errorf("principal not allowed: %s", principal)
		}
	}
	if len(p.AllowedRequesters) > 0 && !contains(p.AllowedRequesters, requester) {
		return fmt.Errorf("requester not allowed")
	}
	return nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if strings.TrimSpace(x) == v {
			return true
		}
	}
	return false
}

func matchPrincipal(allowed []string, v string) bool {
	for _, a := range allowed {
		a = strings.TrimSpace(a)
		if a == "*" || a == v {
			return true
		}
		// simple prefix wildcard: "deploy-*"
		if strings.HasSuffix(a, "*") && strings.HasPrefix(v, strings.TrimSuffix(a, "*")) {
			return true
		}
	}
	return false
}
