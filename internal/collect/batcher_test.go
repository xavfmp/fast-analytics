package collect

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"fastanalytics/internal/store/hits"
)

type recorder struct {
	mu      sync.Mutex
	batches [][]hits.Hit
	ch      chan int
	err     error
}

func newRecorder() *recorder { return &recorder{ch: make(chan int, 100)} }

func (r *recorder) sink(ctx context.Context, hs []hits.Hit) error {
	r.mu.Lock()
	r.batches = append(r.batches, hs)
	r.mu.Unlock()
	r.ch <- len(hs)
	return r.err
}

func waitBatch(t *testing.T, r *recorder) int {
	t.Helper()
	select {
	case n := <-r.ch:
		return n
	case <-time.After(2 * time.Second):
		t.Fatal("no flush")
		return 0
	}
}

func TestBatcherFlushesOnSize(t *testing.T) {
	r := newRecorder()
	b := NewBatcher(r.sink, 3, time.Hour, 100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	for i := 0; i < 3; i++ {
		b.Add(hits.Hit{SiteID: 1})
	}
	if n := waitBatch(t, r); n != 3 {
		t.Fatalf("batch of %d", n)
	}
}

func TestBatcherFlushesOnInterval(t *testing.T) {
	r := newRecorder()
	b := NewBatcher(r.sink, 100, 20*time.Millisecond, 100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	b.Add(hits.Hit{SiteID: 1})
	if n := waitBatch(t, r); n != 1 {
		t.Fatalf("batch of %d", n)
	}
}

func TestBatcherFlushesRemainderOnShutdown(t *testing.T) {
	r := newRecorder()
	b := NewBatcher(r.sink, 100, time.Hour, 100)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { b.Run(ctx); close(done) }()
	b.Add(hits.Hit{SiteID: 1})
	b.Add(hits.Hit{SiteID: 1})
	cancel()
	<-done
	if n := waitBatch(t, r); n != 2 {
		t.Fatalf("batch of %d", n)
	}
}

func TestBatcherDropsWhenFullAndCounts(t *testing.T) {
	b := NewBatcher(newRecorder().sink, 10, time.Hour, 2)
	ok1, ok2, ok3 := b.Add(hits.Hit{}), b.Add(hits.Hit{}), b.Add(hits.Hit{})
	if !ok1 || !ok2 || ok3 || b.Dropped() != 1 {
		t.Fatalf("%v %v %v dropped=%d", ok1, ok2, ok3, b.Dropped())
	}
}

func TestBatcherCountsSinkFailureWithoutBlocking(t *testing.T) {
	r := newRecorder()
	r.err = errors.New("clickhouse down")
	b := NewBatcher(r.sink, 2, time.Hour, 100)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go b.Run(ctx)
	b.Add(hits.Hit{})
	b.Add(hits.Hit{})
	waitBatch(t, r)
	deadline := time.Now().Add(time.Second)
	for b.Dropped() != 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if b.Dropped() != 2 || b.LastError() == nil {
		t.Fatalf("dropped=%d err=%v", b.Dropped(), b.LastError())
	}
	if !b.Add(hits.Hit{}) { // collector keeps accepting
		t.Fatal("Add blocked or refused after sink failure")
	}
}
