package pagination

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/muyiwadosunmu/go-webkit/validator"
)

func TestCalculateMetadata(t *testing.T) {
	tests := []struct {
		name     string
		total    int
		page     int
		pageSize int
		wantLast int
	}{
		{name: "zero records", total: 0, page: 1, pageSize: 20, wantLast: 0},
		{name: "exact pages", total: 40, page: 2, pageSize: 20, wantLast: 2},
		{name: "partial last page", total: 41, page: 1, pageSize: 20, wantLast: 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateMetadata(tc.total, tc.page, tc.pageSize)
			if got.LastPage != tc.wantLast {
				t.Fatalf("LastPage = %d, want %d", got.LastPage, tc.wantLast)
			}
		})
	}
}

func TestParsePagination(t *testing.T) {
	tests := []struct {
		query    string
		wantPage int
		wantSize int
	}{
		{query: "", wantPage: DefaultPage, wantSize: DefaultPageSize},
		{query: "?page=3&page_size=50", wantPage: 3, wantSize: 50},
		{query: "?page=-1&page_size=500", wantPage: DefaultPage, wantSize: DefaultMaxSize},
	}

	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodGet, "/items"+tc.query, nil)
		page, size := ParsePagination(req)
		if page != tc.wantPage || size != tc.wantSize {
			t.Fatalf("ParsePagination(%q) = (%d, %d), want (%d, %d)", tc.query, page, size, tc.wantPage, tc.wantSize)
		}
	}
}

func TestFiltersAndValidation(t *testing.T) {
	f := Filters{
		Page:         2,
		PageSize:     15,
		MaxPageSize:  50,
		Sort:         "-created_at",
		SortSafelist: []string{"created_at", "-created_at"},
	}

	v := validator.New()
	ValidateFilters(v, f)
	if !v.Valid() {
		t.Fatalf("expected valid filters, got %v", v.Errors)
	}
	if f.SortColumn() != "created_at" {
		t.Fatalf("SortColumn() = %q, want created_at", f.SortColumn())
	}
	if f.SortDirection() != "DESC" {
		t.Fatalf("SortDirection() = %q, want DESC", f.SortDirection())
	}
	if f.Limit() != 15 || f.Offset() != 15 {
		t.Fatalf("Limit/Offset = (%d, %d), want (15, 15)", f.Limit(), f.Offset())
	}
}
