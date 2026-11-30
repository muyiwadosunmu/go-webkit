package worker

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBoundedPool_ConcurrencyAndRecovery(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	pool := NewBoundedPool(4, logger, WithAcquireTimeout(10*time.Millisecond))

	var completed atomic.Int64
	const total = 20

	start := make(chan struct{})
	var submitWG sync.WaitGroup
	submitWG.Add(total)

	for i := 0; i < total; i++ {
		go func(id int) {
			defer submitWG.Done()
			<-start
			pool.Go(context.Background(), func(ctx context.Context) {
				if id%5 == 0 {
					panic("simulated panic")
				}
				time.Sleep(2 * time.Millisecond)
				completed.Add(1)
			})
		}(i)
	}

	close(start)
	submitWG.Wait()
	pool.Wait()

	// 4 out of 20 tasks panic (ids 0, 5, 10, 15), 16 complete normally.
	if got := completed.Load(); got != 16 {
		t.Fatalf("completed = %d, want 16", got)
	}
	if got := pool.ActiveCount(); got != 0 {
		t.Fatalf("ActiveCount() = %d, want 0", got)
	}
}

func TestBoundedPool_DetachesCancel(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	pool := NewBoundedPool(2, logger)

	parentCtx, cancel := context.WithCancel(context.Background())
	var ctxErr atomic.Value

	pool.Go(parentCtx, func(ctx context.Context) {
		time.Sleep(15 * time.Millisecond)
		if err := ctx.Err(); err != nil {
			ctxErr.Store(err)
		}
	})
	cancel()
	pool.Wait()

	if err := ctxErr.Load(); err != nil {
		t.Fatalf("expected detached context, got err=%v", err)
	}
}
