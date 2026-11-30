// Package logx provides a bounded asynchronous slog.Handler that offloads
// routine log I/O to a worker pool while synchronously flushing high-severity errors.
package logx

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
)

type logJob struct {
	ctx    context.Context
	record slog.Record
}

// AsyncHandler wraps an inner slog.Handler with a bounded ring channel and worker pool.
// Records at or above forceSyncLevel (default slog.LevelError) bypass the queue and write synchronously.
type AsyncHandler struct {
	inner          slog.Handler
	queue          chan logJob
	forceSyncLevel slog.Level
	dropped        atomic.Uint64
	wg             sync.WaitGroup
	closeOnce      sync.Once
	closed         atomic.Bool
}

// Option configures an AsyncHandler.
type Option func(*asyncConfig)

type asyncConfig struct {
	workers        int
	bufferSize     int
	forceSyncLevel slog.Level
}

// WithWorkers sets the number of background log consumer goroutines (default 2).
func WithWorkers(n int) Option {
	return func(c *asyncConfig) {
		if n > 0 {
			c.workers = n
		}
	}
}

// WithBufferSize sets the bounded channel capacity (default 4096).
func WithBufferSize(size int) Option {
	return func(c *asyncConfig) {
		if size > 0 {
			c.bufferSize = size
		}
	}
}

// WithForceSyncLevel sets the minimum level written synchronously (default slog.LevelError).
func WithForceSyncLevel(lvl slog.Level) Option {
	return func(c *asyncConfig) {
		c.forceSyncLevel = lvl
	}
}

// NewAsyncHandler creates a bounded async slog.Handler wrapping inner.
func NewAsyncHandler(inner slog.Handler, opts ...Option) *AsyncHandler {
	cfg := asyncConfig{
		workers:        2,
		bufferSize:     4096,
		forceSyncLevel: slog.LevelError,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	h := &AsyncHandler{
		inner:          inner,
		queue:          make(chan logJob, cfg.bufferSize),
		forceSyncLevel: cfg.forceSyncLevel,
	}

	h.wg.Add(cfg.workers)
	for i := 0; i < cfg.workers; i++ {
		go h.worker()
	}
	return h
}

func (h *AsyncHandler) worker() {
	defer h.wg.Done()
	for job := range h.queue {
		_ = h.inner.Handle(job.ctx, job.record)
	}
}

// Enabled delegates to the inner handler.
func (h *AsyncHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

// Handle enqueues low-severity records or writes high-severity records synchronously.
func (h *AsyncHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= h.forceSyncLevel || h.closed.Load() {
		return h.inner.Handle(ctx, r)
	}

	job := logJob{
		ctx:    context.WithoutCancel(ctx),
		record: r.Clone(),
	}

	select {
	case h.queue <- job:
		return nil
	default:
		h.dropped.Add(1)
		return nil
	}
}

// WithAttrs returns a new Handler sharing the same underlying async queue.
func (h *AsyncHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &AsyncHandlerWrapper{
		parent: h,
		inner:  h.inner.WithAttrs(attrs),
	}
}

// WithGroup returns a new Handler sharing the same underlying async queue.
func (h *AsyncHandler) WithGroup(name string) slog.Handler {
	return &AsyncHandlerWrapper{
		parent: h,
		inner:  h.inner.WithGroup(name),
	}
}

// DroppedCount returns the total number of log entries dropped due to backpressure.
func (h *AsyncHandler) DroppedCount() uint64 {
	return h.dropped.Load()
}

// Sync closes the queue and waits for all buffered log entries to flush.
func (h *AsyncHandler) Sync() {
	h.closeOnce.Do(func() {
		h.closed.Store(true)
		close(h.queue)
		h.wg.Wait()
	})
}

// AsyncHandlerWrapper delegates Handle through a derived inner handler while sharing the parent queue.
type AsyncHandlerWrapper struct {
	parent *AsyncHandler
	inner  slog.Handler
}

func (w *AsyncHandlerWrapper) Enabled(ctx context.Context, level slog.Level) bool {
	return w.inner.Enabled(ctx, level)
}

func (w *AsyncHandlerWrapper) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= w.parent.forceSyncLevel || w.parent.closed.Load() {
		return w.inner.Handle(ctx, r)
	}
	return w.inner.Handle(context.WithoutCancel(ctx), r)
}

func (w *AsyncHandlerWrapper) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &AsyncHandlerWrapper{parent: w.parent, inner: w.inner.WithAttrs(attrs)}
}

func (w *AsyncHandlerWrapper) WithGroup(name string) slog.Handler {
	return &AsyncHandlerWrapper{parent: w.parent, inner: w.inner.WithGroup(name)}
}
