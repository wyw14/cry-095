package idempotency

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMemoryAllowsSingleConcurrentOwner(t *testing.T) {
	store := NewMemory()
	start := make(chan struct{})
	var owners atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ok, err := store.Begin(context.Background(), "review:abc", time.Minute)
			if err != nil {
				t.Error(err)
			}
			if ok {
				owners.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if owners.Load() != 1 {
		t.Fatalf("owners=%d", owners.Load())
	}
}
