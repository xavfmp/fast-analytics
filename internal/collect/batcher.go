package collect

import (
	"context"
	"sync/atomic"
	"time"
)

// Batcher accumulates hits and flushes them to a sink by size or interval.
// Add never blocks; hits that do not fit, or whose batch the sink rejects,
// are dropped and counted.
type Batcher[T any] struct {
	sink    func(context.Context, []T) error
	size    int
	every   time.Duration
	ch      chan T
	dropped atomic.Uint64
	lastErr atomic.Pointer[error]
}

func NewBatcher[T any](sink func(context.Context, []T) error, size int, every time.Duration, buffer int) *Batcher[T] {
	return &Batcher[T]{sink: sink, size: size, every: every, ch: make(chan T, buffer)}
}

func (b *Batcher[T]) Add(h T) bool {
	select {
	case b.ch <- h:
		return true
	default:
		b.dropped.Add(1)
		return false
	}
}

func (b *Batcher[T]) Dropped() uint64 { return b.dropped.Load() }

func (b *Batcher[T]) LastError() error {
	if p := b.lastErr.Load(); p != nil {
		return *p
	}
	return nil
}

func (b *Batcher[T]) flush(ctx context.Context, batch []T) {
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
func (b *Batcher[T]) Run(ctx context.Context) {
	t := time.NewTicker(b.every)
	defer t.Stop()
	batch := make([]T, 0, b.size)
	for {
		select {
		case h := <-b.ch:
			batch = append(batch, h)
			if len(batch) >= b.size {
				b.flush(ctx, batch)
				batch = make([]T, 0, b.size)
			}
		case <-t.C:
			b.flush(ctx, batch)
			batch = make([]T, 0, b.size)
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
