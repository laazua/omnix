package store

import "testing"

func TestDeleteResource(t *testing.T) {
	setupStoreTestDB(t)
	id, _, err := CreateResource(map[string]string{"name": "vm-2", "type": "云主机", "provider": "aws", "region": "us-east-1", "status": "空闲", "owner": "u", "department": "d"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := DeleteResource(id, "admin")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}
