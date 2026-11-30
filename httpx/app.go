package httpx

import (
	"context"
	"net/http"
	"time"
)

type ctxKey int

const valuesKey ctxKey = 1

// Values holds per-request metadata stored in context.Context.
type Values struct {
	TraceID    string
	Now        time.Time
	StatusCode int
}

// Handler is an HTTP handler that returns an error for centralized handling.
type Handler func(ctx context.Context, w http.ResponseWriter, r *http.Request) error

// Middleware wraps a Handler.
type Middleware func(Handler) Handler

// App wraps *http.ServeMux with error-returning handlers and middleware chaining.
type App struct {
	mux          *http.ServeMux
	mw           []Middleware
	errorHandler func(context.Context, http.ResponseWriter, error)
}

// NewApp constructs an App backed by mux (or a new http.ServeMux if nil).
func NewApp(mux *http.ServeMux, errorHandler func(context.Context, http.ResponseWriter, error), mw ...Middleware) *App {
	if mux == nil {
		mux = http.NewServeMux()
	}
	return &App{
		mux:          mux,
		mw:           mw,
		errorHandler: errorHandler,
	}
}

// Handle registers a Handler on the ServeMux for the given pattern (e.g. "GET /v1/health").
func (a *App) Handle(pattern string, handler Handler, mw ...Middleware) {
	handler = wrapMiddleware(mw, handler)
	handler = wrapMiddleware(a.mw, handler)

	a.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), valuesKey, &Values{
			Now: time.Now().UTC(),
		})
		if err := handler(ctx, w, r.WithContext(ctx)); err != nil && a.errorHandler != nil {
			a.errorHandler(ctx, w, err)
		}
	})
}

// ServeHTTP implements http.Handler.
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mux.ServeHTTP(w, r)
}

// GetValues extracts the per-request *Values from ctx if present.
func GetValues(ctx context.Context) (*Values, bool) {
	v, ok := ctx.Value(valuesKey).(*Values)
	return v, ok
}

// Respond writes a JSON response with statusCode (or 204 No Content with no body).
func Respond(ctx context.Context, w http.ResponseWriter, data any, statusCode int) error {
	if v, ok := GetValues(ctx); ok {
		v.StatusCode = statusCode
	}
	if statusCode == http.StatusNoContent {
		w.WriteHeader(statusCode)
		return nil
	}
	return WriteJSON(w, statusCode, data, nil)
}

func wrapMiddleware(mw []Middleware, handler Handler) Handler {
	for i := len(mw) - 1; i >= 0; i-- {
		if mw[i] != nil {
			handler = mw[i](handler)
		}
	}
	return handler
}
