// Package resilience provides an HTTP RoundTripper circuit breaker
// for protecting outbound service calls without external dependencies.
package resilience

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// ErrCircuitOpen is returned when the circuit breaker is open and rejecting requests.
var ErrCircuitOpen = errors.New("resilience: circuit breaker is open")

// State represents the circuit breaker state.
type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// Config configures the HTTP circuit breaker.
type Config struct {
	Name                string
	Timeout             time.Duration
	OpenDuration        time.Duration
	ConsecutiveFailures int
	HalfOpenMaxRequests int
	Logger              *slog.Logger
	Transport           http.RoundTripper
}

// RoundTripper wraps an http.RoundTripper with a thread-safe circuit breaker.
type RoundTripper struct {
	mu                  sync.Mutex
	name                string
	state               State
	failures            int
	halfOpenInFlight    int
	halfOpenSuccesses   int
	openedAt            time.Time
	openDuration        time.Duration
	consecutiveFailures int
	halfOpenMax         int
	logger              *slog.Logger
	transport           http.RoundTripper
}

// NewHTTPClient returns an *http.Client protected by a circuit-breaking RoundTripper.
func NewHTTPClient(cfg Config) *http.Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 10 * time.Second
	}
	return &http.Client{
		Timeout:   cfg.Timeout,
		Transport: NewRoundTripper(cfg),
	}
}

// NewRoundTripper creates a circuit-breaking http.RoundTripper.
func NewRoundTripper(cfg Config) *RoundTripper {
	if cfg.Name == "" {
		cfg.Name = "http-client"
	}
	if cfg.OpenDuration <= 0 {
		cfg.OpenDuration = 60 * time.Second
	}
	if cfg.ConsecutiveFailures <= 0 {
		cfg.ConsecutiveFailures = 5
	}
	if cfg.HalfOpenMaxRequests <= 0 {
		cfg.HalfOpenMaxRequests = 3
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.Transport == nil {
		cfg.Transport = http.DefaultTransport
	}

	return &RoundTripper{
		name:                cfg.Name,
		state:               StateClosed,
		openDuration:        cfg.OpenDuration,
		consecutiveFailures: cfg.ConsecutiveFailures,
		halfOpenMax:         cfg.HalfOpenMaxRequests,
		logger:              cfg.Logger,
		transport:           cfg.Transport,
	}
}

// State returns the current breaker state.
func (rt *RoundTripper) State() State {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.state == StateOpen && time.Since(rt.openedAt) >= rt.openDuration {
		return StateHalfOpen
	}
	return rt.state
}

// RoundTrip executes req through the circuit breaker. HTTP 5xx and 429 count as failures.
func (rt *RoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := rt.beforeRequest(); err != nil {
		return nil, err
	}

	start := time.Now()
	resp, err := rt.transport.RoundTrip(req)
	duration := time.Since(start)

	if err != nil {
		rt.afterRequest(false)
		rt.logger.Error("outbound http call failed",
			slog.String("service", rt.name),
			slog.String("method", req.Method),
			slog.String("url", req.URL.String()),
			slog.Duration("duration", duration),
			slog.Any("error", err),
		)
		return nil, err
	}

	if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
		rt.afterRequest(false)
		return resp, fmt.Errorf("upstream %s returned status %d", rt.name, resp.StatusCode)
	}

	rt.afterRequest(true)
	return resp, nil
}

func (rt *RoundTripper) beforeRequest() error {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	switch rt.state {
	case StateOpen:
		if time.Since(rt.openedAt) >= rt.openDuration {
			rt.setStateLocked(StateHalfOpen)
			rt.halfOpenInFlight = 1
			rt.halfOpenSuccesses = 0
			return nil
		}
		return ErrCircuitOpen
	case StateHalfOpen:
		if rt.halfOpenInFlight >= rt.halfOpenMax {
			return ErrCircuitOpen
		}
		rt.halfOpenInFlight++
		return nil
	default:
		return nil
	}
}

func (rt *RoundTripper) afterRequest(success bool) {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	if rt.state == StateHalfOpen {
		rt.halfOpenInFlight--
		if !success {
			rt.setStateLocked(StateOpen)
			rt.openedAt = time.Now()
			return
		}
		rt.halfOpenSuccesses++
		if rt.halfOpenSuccesses >= rt.halfOpenMax {
			rt.failures = 0
			rt.setStateLocked(StateClosed)
		}
		return
	}

	if success {
		rt.failures = 0
		return
	}

	rt.failures++
	if rt.failures >= rt.consecutiveFailures {
		rt.setStateLocked(StateOpen)
		rt.openedAt = time.Now()
	}
}

func (rt *RoundTripper) setStateLocked(next State) {
	if rt.state == next {
		return
	}
	prev := rt.state
	rt.state = next
	rt.logger.Warn("circuit breaker state transition",
		slog.String("service", rt.name),
		slog.String("from", prev.String()),
		slog.String("to", next.String()),
	)
}
