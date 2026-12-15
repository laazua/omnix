package store

import (
	"testing"

	"omnix/internal/domain"
)

func TestDeleteResourceBlockedByOpenTicket(t *testing.T) {
	setupStoreTestDB(t)
	id, _, err := CreateResource(map[string]string{"name": "vm-1", "type": "云主机", "provider": "aws", "region": "us-east-1", "status": "在用", "owner": "u", "department": "d"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateRelease(id, "admin"); err != nil {
		t.Fatal(err)
	}
	_, err = DeleteResource(id, "admin")
	if err == nil {
		t.Fatal("expected error")
	}
	if _, ok := err.(*domain.ValidationError); !ok {
		t.Fatalf("expected validation error, got %T: %v", err, err)
	}

	id2, _, err := CreateResource(map[string]string{"name": "vm-2", "type": "云主机", "provider": "aws", "region": "us-east-1", "status": "空闲", "owner": "u", "department": "d"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := DeleteResource(id2, "admin")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}
