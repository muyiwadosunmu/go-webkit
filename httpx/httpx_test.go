package httpx

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/muyiwadosunmu/go-webkit/validator"
)

func TestReadAndWriteJSON(t *testing.T) {
	type payload struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{name: "valid and trimmed", body: `{"name":"  Alice  ","email":"alice@example.com "}`},
		{name: "empty body", body: "", wantErr: "body must not be empty"},
		{name: "unknown field", body: `{"name":"Alice","extra":1}`, wantErr: `unknown key "extra"`},
		{name: "bad syntax", body: `{"name":`, wantErr: "badly-formed JSON"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			rr := httptest.NewRecorder()
			var dst payload
			err := ReadJSON(rr, req, &dst)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("ReadJSON() err = %v, want substring %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ReadJSON() unexpected err = %v", err)
			}
			if dst.Name != "Alice" || dst.Email != "alice@example.com" {
				t.Fatalf("TrimStrings failed: %+v", dst)
			}
		})
	}
}

func TestAppAndQueryHelpers(t *testing.T) {
	app := NewApp(nil, func(ctx context.Context, w http.ResponseWriter, err error) {
		if re, ok := IsRequestError(err); ok {
			_ = WriteJSON(w, re.Status, ErrorResponse{Error: re.Message, Fields: re.Fields}, nil)
			return
		}
		_ = WriteJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal"}, nil)
	})

	app.Handle("GET /items/{id}", func(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
		id := Param(r, "id")
		if id == "bad" {
			return NewRequestError(http.StatusBadRequest, "invalid id")
		}
		return Respond(ctx, w, Envelope{"id": id}, http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/items/123", nil)
	rr := httptest.NewRecorder()
	app.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}

	reqBad := httptest.NewRequest(http.MethodGet, "/items/bad", nil)
	rrBad := httptest.NewRecorder()
	app.ServeHTTP(rrBad, reqBad)
	if rrBad.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rrBad.Code)
	}

	qs, _ := url.ParseQuery("q=hello&tags=a,b&limit=notint")
	v := validator.New()
	if got := ReadString(qs, "q", "def"); got != "hello" {
		t.Fatalf("ReadString = %q, want hello", got)
	}
	if got := ReadCSV(qs, "tags", nil); len(got) != 2 {
		t.Fatalf("ReadCSV = %v, want 2 items", got)
	}
	_ = ReadInt(qs, "limit", 10, v)
	if v.Valid() {
		t.Fatal("expected validator error for non-int limit")
	}
}
