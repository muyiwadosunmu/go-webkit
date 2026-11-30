// Package worker provides bounded background goroutine execution with
// panic recovery, context cancellation detachment, and graceful shutdown waiting.
package worker

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

// BoundedPool limits concurrent background goroutines using a semaphore channel,
// falling back to inline execution if the acquire timeout expires so tasks are never dropped.
type BoundedPool struct {
	sem            chan struct{}
	wg             sync.WaitGroup
	logger         *slog.Logger
	acquireTimeout time.Duration
	inlineFallback bool
	active         atomic.Int64
}

// Option configures a BoundedPool.
type Option func(*BoundedPool)

// WithAcquireTimeout sets how long Go waits for a worker slot before running inline (default 200ms).
func WithAcquireTimeout(d time.Duration) Option {
	return func(p *BoundedPool) {
		if d >= 0 {
			p.acquireTimeout = d
		}
	}
}

// WithInlineFallback controls whether tasks run synchronously when the pool is saturated (default true).
func WithInlineFallback(enabled bool) Option {
	return func(p *BoundedPool) {
		p.inlineFallback = enabled
	}
}

// NewBoundedPool creates a BoundedPool with maxConcurrency slots.
// If maxConcurrency <= 0, it defaults to 32. If logger is nil, slog.Default() is used.
func NewBoundedPool(maxConcurrency int, logger *slog.Logger, opts ...Option) *BoundedPool {
	if maxConcurrency <= 0 {
		maxConcurrency = 32
	}
	if logger == nil {
		logger = slog.Default()
	}
	p := &BoundedPool{
		sem:            make(chan struct{}, maxConcurrency),
		logger:         logger,
		acquireTimeout: 200 * time.Millisecond,
		inlineFallback: true,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Go executes fn in a bounded background goroutine with panic recovery.
// The passed context is detached from parent cancellation via context.WithoutCancel
// so in-flight background work can finish after an HTTP request completes.
func (p *BoundedPool) Go(ctx context.Context, fn func(ctx context.Context)) {
	bgCtx := context.WithoutCancel(ctx)

	// Phase 1: fast non-blocking acquire
	select {
	case p.sem <- struct{}{}:
		p.spawn(bgCtx, fn)
		return
	default:
	}

	// Phase 2: timed wait
	timer := time.NewTimer(p.acquireTimeout)
	defer timer.Stop()

	select {
	case p.sem <- struct{}{}:
		p.spawn(bgCtx, fn)
		return
	case <-timer.C:
		if p.inlineFallback {
			p.logger.Warn("worker: pool saturated, executing task inline")
			p.runSafely(bgCtx, fn)
			return
		}
		// Block until a slot frees up
		p.sem <- struct{}{}
		p.spawn(bgCtx, fn)
	}
}

func (p *BoundedPool) spawn(ctx context.Context, fn func(context.Context)) {
	p.wg.Add(1)
	p.active.Add(1)
	go func() {
		defer p.wg.Done()
		defer p.active.Add(-1)
		defer func() { <-p.sem }()
		p.runSafely(ctx, fn)
	}()
}

func (p *BoundedPool) runSafely(ctx context.Context, fn func(context.Context)) {
	defer func() {
		if r := recover(); r != nil {
			p.logger.Error("worker: background task panicked",
				slog.Any("panic", r),
				slog.String("stack", string(debug.Stack())),
			)
		}
	}()
	fn(ctx)
}

// Wait blocks until all spawned background tasks finish.
func (p *BoundedPool) Wait() {
	p.wg.Wait()
}

// ActiveCount returns the number of currently executing background tasks.
func (p *BoundedPool) ActiveCount() int64 {
	return p.active.Load()
}
