package logx

import (
	"bytes"
	"log/slog"
	"strings"
	"sync"
	"testing"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

func TestAsyncHandler_FlushAndErrorSync(t *testing.T) {
	var out syncBuffer
	inner := slog.NewJSONHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug})
	async := NewAsyncHandler(inner, WithWorkers(2), WithBufferSize(64))

	logger := slog.New(async)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			logger.Info("async message", slog.Int("n", n))
		}(i)
	}
	wg.Wait()

	// Error level must write synchronously right away.
	logger.Error("critical sync failure")
	if !strings.Contains(out.String(), "critical sync failure") {
		t.Fatal("expected error log to flush synchronously")
	}

	async.Sync()
	if count := strings.Count(out.String(), "async message"); count != 20 {
		t.Fatalf("flushed info count = %d, want 20", count)
	}
}
