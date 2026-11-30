package resilience

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestCircuitBreaker_TripsAndRecovers(t *testing.T) {
	var failMode atomic.Bool
	failMode.Store(true)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failMode.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	rt := NewRoundTripper(Config{
		Name:                "pay-api",
		ConsecutiveFailures: 2,
		OpenDuration:        30 * time.Millisecond,
		HalfOpenMaxRequests: 1,
		Logger:              slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	client := &http.Client{Transport: rt}

	// 2 consecutive 503s should trip the breaker open.
	for i := 0; i < 2; i++ {
		if _, err := client.Get(srv.URL); err == nil {
			t.Fatalf("expected error on attempt %d", i+1)
		}
	}
	if rt.State() != StateOpen {
		t.Fatalf("state = %v, want open", rt.State())
	}

	// Immediate call must fail fast with ErrCircuitOpen.
	if _, err := client.Get(srv.URL); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen, got %v", err)
	}

	// Wait for OpenDuration -> half-open -> healthy response closes breaker.
	failMode.Store(false)
	time.Sleep(40 * time.Millisecond)

	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatalf("expected recovery call to succeed, got %v", err)
	}
	_ = resp.Body.Close()

	if rt.State() != StateClosed {
		t.Fatalf("state = %v, want closed", rt.State())
	}
}
