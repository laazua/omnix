package store

import (
	"sync"
	"testing"
)

func TestFulfillTicketConcurrentAllocation(t *testing.T) {
	setupStoreTestDB(t)
	resID, _, err := CreateResource(map[string]string{"name": "vm-1", "type": "云主机", "status": "空闲", "owner": "o", "department": "d"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	makeTicket := func() int64 {
		id, err := CreateApplication(map[string]string{"resource_type": "云主机", "purpose": "p", "quantity": "1"}, "alice")
		if err != nil {
			t.Fatal(err)
		}
		if err := ApproveTicket(id, "admin"); err != nil {
			t.Fatal(err)
		}
		if err := StartTicket(id, "ops"); err != nil {
			t.Fatal(err)
		}
		return id
	}
	t1 := makeTicket()
	t2 := makeTicket()

	var wg sync.WaitGroup
	errs := make([]error, 2)
	ids := []int64{t1, t2}
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rid := resID
			errs[i] = FulfillTicket(ids[i], "ops", &rid)
		}(i)
	}
	wg.Wait()

	success := 0
	for _, err := range errs {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly 1 success, got %d errs=%v", success, errs)
	}
	res, err := GetResource(resID)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "在用" {
		t.Fatalf("status=%s", res.Status)
	}
}

func TestApproveTicketConcurrent(t *testing.T) {
	setupStoreTestDB(t)
	id, err := CreateApplication(map[string]string{"resource_type": "云主机", "purpose": "p", "quantity": "1"}, "alice")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = ApproveTicket(id, "admin")
		}(i)
	}
	wg.Wait()
	success := 0
	for _, err := range errs {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly 1 success, got %d errs=%v", success, errs)
	}
	tk, err := GetTicket(id)
	if err != nil {
		t.Fatal(err)
	}
	if tk.Status != "待处理" {
		t.Fatalf("status=%s", tk.Status)
	}
}

func TestCreateReleaseConcurrentDedup(t *testing.T) {
	setupStoreTestDB(t)
	resID, _, err := CreateResource(map[string]string{"name": "vm-2", "type": "云主机", "status": "在用", "owner": "o", "department": "d"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = CreateRelease(resID, "alice")
		}(i)
	}
	wg.Wait()
	success := 0
	for _, err := range errs {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly 1 success, got %d errs=%v", success, errs)
	}
}
