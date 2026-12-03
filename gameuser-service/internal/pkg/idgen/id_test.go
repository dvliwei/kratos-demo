package idgen

import (
	"sync"
	"testing"
)

func TestGeneratorOrdersAndRejectsClockRollback(t *testing.T) {
	g, err := New(7)
	if err != nil {
		t.Fatal(err)
	}
	now := int64(1796256000000)
	g.now = func() int64 { return now }
	a, err := g.Next()
	if err != nil {
		t.Fatal(err)
	}
	b, err := g.Next()
	if err != nil || b != a+1 {
		t.Fatalf("ids %d, %d, err %v", a, b, err)
	}
	if (a>>12)&1023 != 7 {
		t.Fatal("node missing from id")
	}
	now--
	if _, err := g.Next(); err == nil {
		t.Fatal("accepted clock rollback")
	}
}

func TestGeneratorLimits(t *testing.T) {
	for _, node := range []int64{-1, 1024} {
		if _, err := New(node); err == nil {
			t.Fatalf("accepted node %d", node)
		}
	}
	g, _ := New(0)
	g.now = func() int64 { return 1796256000000 }
	for i := 0; i < 4096; i++ {
		if _, err := g.Next(); err != nil {
			t.Fatalf("id %d: %v", i, err)
		}
	}
	if _, err := g.Next(); err == nil {
		t.Fatal("accepted exhausted sequence")
	}
	g.now = func() int64 { return 0 }
	if _, err := g.Next(); err == nil {
		t.Fatal("accepted time before epoch")
	}
}

func TestConcurrentIDsAndNodeIsolation(t *testing.T) {
	g, _ := New(1)
	g.now = func() int64 { return 1796256000000 }
	other, _ := New(2)
	other.now = g.now
	id, err := other.Next()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int64]bool{id: true}
	ids := make(chan int64, 256)
	errors := make(chan error, 256)
	var wg sync.WaitGroup
	for i := 0; i < 256; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := g.Next()
			if err != nil {
				errors <- err
				return
			}
			ids <- id
		}()
	}
	wg.Wait()
	close(ids)
	close(errors)
	for err := range errors {
		t.Fatal(err)
	}
	for id := range ids {
		if seen[id] {
			t.Fatalf("duplicate ID %d", id)
		}
		seen[id] = true
	}
	if len(seen) != 257 {
		t.Fatalf("missing IDs: got %d", len(seen))
	}
}
