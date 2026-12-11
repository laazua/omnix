package app

import (
	"testing"
)

func FuzzCleanValidate(f *testing.F) {
	seeds := []map[string]string{
		{"name": "vm", "type": "云主机", "status": "在用", "owner": "o", "department": "d"},
		{"name": "", "type": "bad", "status": "bad", "owner": "", "department": "", "billing_cycle": "x", "purchased_on": "2026-13-40", "expires_on": "nope", "cost_amount": "1..2", "cloud_account_id": "abc", "tags": "a;b"},
		{"tags": "[\"a\"]", "currency": "usd", "released_at": "2026-12-11T00:00:00Z"},
	}
	for _, s := range seeds {
		f.Add(s["name"], s["type"], s["status"], s["owner"], s["department"], s["billing_cycle"], s["purchased_on"], s["expires_on"], s["cost_amount"], s["cloud_account_id"], s["tags"], s["currency"], s["released_at"])
	}
	f.Fuzz(func(t *testing.T, name, typ, status, owner, dept, cycle, purchased, expires, amount, accountID, tags, currency, released string) {
		data := clean(map[string]string{
			"name": name, "type": typ, "status": status, "owner": owner, "department": dept,
			"billing_cycle": cycle, "purchased_on": purchased, "expires_on": expires,
			"cost_amount": amount, "cloud_account_id": accountID, "tags": tags,
			"currency": currency, "released_at": released,
		})
		_ = validate(data)
		_ = isValidDate(purchased)
		_ = isValidDate(expires)
		_ = isValidDateTime(released)
		_ = isValidAmount(amount)
	})
}

func FuzzParseRegionsJSON(f *testing.F) {
	for _, s := range []string{"[]", "[\"cn-hangzhou\"]", "not-json", "[1,2]", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_ = parseRegionsJSON(s)
		_ = normalizeRegions([]string{s, " cn-hz ", s})
	})
}

func FuzzIsValidAmount(f *testing.F) {
	for _, s := range []string{"", "0", "12.34", "001", "1.", ".1", "1..2", "abc", "-1"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_ = isValidAmount(s)
	})
}
