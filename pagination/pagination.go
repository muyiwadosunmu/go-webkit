// Package pagination provides request parsing, validation, sorting safelists,
// and response metadata helpers for paginated APIs.
package pagination

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/muyiwadosunmu/go-webkit/validator"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	DefaultMaxSize  = 100
)

// Filters holds pagination and sorting parameters.
type Filters struct {
	Page         int
	PageSize     int
	MaxPageSize  int
	Sort         string
	SortSafelist []string
}

// Metadata describes page boundaries for a paginated response.
type Metadata struct {
	CurrentPage  int `json:"current_page,omitempty"`
	PageSize     int `json:"page_size,omitempty"`
	FirstPage    int `json:"first_page,omitempty"`
	LastPage     int `json:"last_page,omitempty"`
	TotalRecords int `json:"total_records,omitempty"`
}

// PageResponse is a generic envelope for paginated lists.
type PageResponse[T any] struct {
	Items      []T `json:"items"`
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalPages int `json:"total_pages"`
}

// CalculateMetadata computes pagination metadata from totalRecords, page, and pageSize.
func CalculateMetadata(totalRecords, page, pageSize int) Metadata {
	if totalRecords <= 0 || pageSize <= 0 {
		return Metadata{}
	}
	return Metadata{
		CurrentPage:  page,
		PageSize:     pageSize,
		FirstPage:    1,
		LastPage:     int(math.Ceil(float64(totalRecords) / float64(pageSize))),
		TotalRecords: totalRecords,
	}
}

// ParsePagination extracts page and page_size query parameters with safe defaults.
func ParsePagination(r *http.Request) (page, pageSize int) {
	page = DefaultPage
	pageSize = DefaultPageSize
	qs := r.URL.Query()

	if p, err := strconv.Atoi(qs.Get("page")); err == nil && p > 0 {
		page = p
	}
	if ps, err := strconv.Atoi(qs.Get("page_size")); err == nil && ps > 0 {
		if ps > DefaultMaxSize {
			ps = DefaultMaxSize
		}
		pageSize = ps
	}
	return page, pageSize
}

// SortColumn returns the validated SQL column name without a leading '-' prefix.
// It panics if f.Sort is not in f.SortSafelist; call ValidateFilters first.
func (f Filters) SortColumn() string {
	for _, safe := range f.SortSafelist {
		if f.Sort == safe {
			return strings.TrimPrefix(f.Sort, "-")
		}
	}
	panic("unsafe sort parameter: " + f.Sort)
}

// SortDirection returns "DESC" if f.Sort starts with '-', otherwise "ASC".
func (f Filters) SortDirection() string {
	if strings.HasPrefix(f.Sort, "-") {
		return "DESC"
	}
	return "ASC"
}

// Limit returns the SQL LIMIT value.
func (f Filters) Limit() int {
	return f.PageSize
}

// Offset returns the SQL OFFSET value.
func (f Filters) Offset() int {
	if f.Page < 1 {
		return 0
	}
	return (f.Page - 1) * f.PageSize
}

// ValidateFilters validates pagination and sort parameters into v.
func ValidateFilters(v *validator.Validator, f Filters) {
	maxSize := f.MaxPageSize
	if maxSize <= 0 {
		maxSize = DefaultMaxSize
	}

	v.Check(f.Page > 0, "page", "must be greater than zero")
	v.Check(f.Page <= 10_000_000, "page", "must be a maximum of 10 million")
	v.Check(f.PageSize > 0, "page_size", "must be greater than zero")
	v.Check(f.PageSize <= maxSize, "page_size", "exceeds maximum page size")
	if len(f.SortSafelist) > 0 {
		v.Check(validator.In(f.Sort, f.SortSafelist...), "sort", "invalid sort value")
	}
}
