package collect

import (
	"context"
	"sync/atomic"
	"time"

	"fastanalytics/internal/store/hits"
)

// Batcher accumulates hits and flushes them to a sink by size or interval.
// Add never blocks; hits that do not fit, or whose batch the sink rejects,
// are dropped and counted.
type Batcher struct {
	sink    func(context.Context, []hits.Hit) error
	size    int
	every   time.Duration
	ch      chan hits.Hit
	dropped atomic.Uint64
	lastErr atomic.Pointer[error]
}

func NewBatcher(sink func(context.Context, []hits.Hit) error, size int, every time.Duration, buffer int) *Batcher {
	return &Batcher{sink: sink, size: size, every: every, ch: make(chan hits.Hit, buffer)}
}

func (b *Batcher) Add(h hits.Hit) bool {
	select {
	case b.ch <- h:
		return true
	default:
		b.dropped.Add(1)
		return false
	}
}

func (b *Batcher) Dropped() uint64 { return b.dropped.Load() }

func (b *Batcher) LastError() error {
	if p := b.lastErr.Load(); p != nil {
		return *p
	}
	return nil
}

func (b *Batcher) flush(ctx context.Context, batch []hits.Hit) {
	if len(batch) == 0 {
		return
	}
	if err := b.sink(ctx, batch); err != nil {
		b.dropped.Add(uint64(len(batch)))
		b.lastErr.Store(&err)
		return
	}
	b.lastErr.Store(nil)
}

// Run blocks until ctx is cancelled, then flushes what is left.
func (b *Batcher) Run(ctx context.Context) {
	t := time.NewTicker(b.every)
	defer t.Stop()
	batch := make([]hits.Hit, 0, b.size)
	for {
		select {
		case h := <-b.ch:
			batch = append(batch, h)
			if len(batch) >= b.size {
				b.flush(ctx, batch)
				batch = make([]hits.Hit, 0, b.size)
			}
		case <-t.C:
			b.flush(ctx, batch)
			batch = make([]hits.Hit, 0, b.size)
		case <-ctx.Done():
			for {
				select {
				case h := <-b.ch:
					batch = append(batch, h)
					continue
				default:
				}
				break
			}
			fctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			b.flush(fctx, batch)
			cancel()
			return
		}
	}
}
