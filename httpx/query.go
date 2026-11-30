package httpx

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/muyiwadosunmu/go-webkit/validator"
)

// Param returns the Go 1.22+ ServeMux path value for name.
func Param(r *http.Request, name string) string {
	return r.PathValue(name)
}

// ReadString returns the trimmed query parameter for key, or defaultValue if empty.
func ReadString(qs url.Values, key, defaultValue string) string {
	s := strings.TrimSpace(qs.Get(key))
	if s == "" {
		return defaultValue
	}
	return s
}

// ReadCSV splits a comma-separated query parameter into trimmed non-empty elements.
func ReadCSV(qs url.Values, key string, defaultValue []string) []string {
	csv := strings.TrimSpace(qs.Get(key))
	if csv == "" {
		return defaultValue
	}
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return defaultValue
	}
	return out
}

// ReadInt parses an integer query parameter, recording an error on v if invalid.
func ReadInt(qs url.Values, key string, defaultValue int, v *validator.Validator) int {
	s := strings.TrimSpace(qs.Get(key))
	if s == "" {
		return defaultValue
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		if v != nil {
			v.AddError(key, "must be an integer value")
		}
		return defaultValue
	}
	return i
}
