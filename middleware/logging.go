package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// ResponseRecorder wraps http.ResponseWriter to capture the written HTTP status code and byte count.
type ResponseRecorder struct {
	http.ResponseWriter
	StatusCode int
	Bytes      int
}

// NewResponseRecorder initializes a ResponseRecorder with a default 200 OK status.
func NewResponseRecorder(w http.ResponseWriter) *ResponseRecorder {
	return &ResponseRecorder{
		ResponseWriter: w,
		StatusCode:     http.StatusOK,
	}
}

// WriteHeader captures code and delegates to the underlying ResponseWriter.
func (r *ResponseRecorder) WriteHeader(code int) {
	r.StatusCode = code
	r.ResponseWriter.WriteHeader(code)
}

// Write tracks bytes written and delegates to the underlying ResponseWriter.
func (r *ResponseRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.Bytes += n
	return n, err
}

// RequestLogger logs each HTTP request's method, path, status, bytes, duration, and request_id via slog.
func RequestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := NewResponseRecorder(w)

			next.ServeHTTP(rec, r)

			logger.Info("http request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.StatusCode),
				slog.Int("bytes", rec.Bytes),
				slog.Duration("duration", time.Since(start)),
				slog.String("request_id", GetRequestID(r.Context())),
			)
		})
	}
}

var defaultSensitiveKeys = []string{
	"password", "pin", "token", "secret", "authorization", "api_key", "apikey", "cvv", "card_number",
}

// RedactMap returns a shallow-cloned map with sensitive keys replaced by "[REDACTED]".
func RedactMap(data map[string]any, extraKeys ...string) map[string]any {
	if data == nil {
		return nil
	}
	redacted := make(map[string]any, len(data))
	for k, v := range data {
		if isSensitiveKey(k, extraKeys) {
			redacted[k] = "[REDACTED]"
			continue
		}
		if nested, ok := v.(map[string]any); ok {
			redacted[k] = RedactMap(nested, extraKeys...)
			continue
		}
		redacted[k] = v
	}
	return redacted
}

func isSensitiveKey(key string, extraKeys []string) bool {
	lower := strings.ToLower(key)
	for _, s := range defaultSensitiveKeys {
		if strings.Contains(lower, s) {
			return true
		}
	}
	for _, s := range extraKeys {
		if strings.Contains(lower, strings.ToLower(s)) {
			return true
		}
	}
	return false
}
