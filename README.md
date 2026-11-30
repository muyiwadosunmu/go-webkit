# go-webkit

A lightweight, zero-dependency Go backend toolkit extracted from production microservices. Built around Go standard library interfaces (`net/http`, `io.Reader`, `context.Context`, `log/slog`, `database/sql`).

## Installation

```bash
go get github.com/muyiwadosunmu/go-webkit@v0.1.0
```

## Packages

| Package | Purpose |
| :--- | :--- |
| `httpx` | JSON `ReadJSON`/`WriteJSON`, `TrimStrings`, query parsers, `ErrorResponse`, and `ServeMux` `App` wrapper |
| `middleware` | `RecoverPanic`, `SecurityHeaders`, `CORS`, per-IP `RateLimiter`, `RequestID`, `RequestLogger`, `RedactMap` |
| `pagination` | `Filters`, `SortSafelist`, `Metadata`, `PageResponse[T]`, `ParsePagination`, `CalculateMetadata` |
| `validator` | Table-friendly `Validator` (`Check`, `AddError`, `Valid`, `In`, `Matches`, `Unique`) + common regexes |
| `worker` | `BoundedPool` semaphore-bounded goroutines with `context.WithoutCancel` and panic recovery |
| `logx` | `AsyncHandler` (`slog.Handler` with bounded ring channel + synchronous `Error`+ flush + `Sync`) |
| `dbx` | `OpenSQL`, generic `ExecTx`, and PostgreSQL SQLSTATE error helpers (`IsUniqueViolation`, `IsDeadlock`) |
| `crypto` | `GenerateOTP`, constant-time `VerifyHMACSHA256`/`512`, `SHA256Hex` |
| `config` | 12-factor environment loaders (`EnvString`, `EnvRequired`, `EnvInt`, `EnvBool`, `EnvDuration`) |
| `resilience` | Thread-safe HTTP `RoundTripper` circuit breaker (`NewHTTPClient`) |

## Quick Example

```go
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/muyiwadosunmu/go-webkit/httpx"
	"github.com/muyiwadosunmu/go-webkit/middleware"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	app := httpx.NewApp(nil, func(ctx context.Context, w http.ResponseWriter, err error) {
		if re, ok := httpx.IsRequestError(err); ok {
			_ = httpx.WriteJSON(w, re.Status, httpx.ErrorResponse{Error: re.Message, Fields: re.Fields}, nil)
			return
		}
		_ = httpx.WriteJSON(w, http.StatusInternalServerError, httpx.ErrorResponse{Error: "internal error"}, nil)
	})

	app.Handle("GET /health", func(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
		return httpx.Respond(ctx, w, httpx.Envelope{"status": "ok"}, http.StatusOK)
	})

	handler := middleware.RecoverPanic(logger)(middleware.RequestID(middleware.RequestLogger(logger)(app)))
	_ = http.ListenAndServe(":8080", handler)
}
```
