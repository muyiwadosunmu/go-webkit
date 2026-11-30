// Package httpx provides stdlib-first HTTP JSON encoding/decoding, query parameter
// parsing, structured error envelopes, and a lightweight ServeMux app wrapper.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
)

// Envelope is a flexible top-level JSON response map.
type Envelope map[string]any

// DefaultMaxBodyBytes limits JSON request bodies to 1 MiB.
const DefaultMaxBodyBytes int64 = 1_048_576

// WriteJSON encodes data as JSON, attaches optional headers, and writes status to w.
func WriteJSON(w http.ResponseWriter, status int, data any, headers http.Header) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}
	js = append(js, '\n')

	for k, v := range headers {
		w.Header()[k] = v
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(js)
	return err
}

// ReadJSON decodes a single JSON object from r into dst with a 1 MiB body limit,
// disallowing unknown fields and returning clear, user-safe error messages.
func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	return ReadJSONWithLimit(w, r, dst, DefaultMaxBodyBytes)
}

// ReadJSONWithLimit behaves like ReadJSON with a custom maxBytes limit.
func ReadJSONWithLimit(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	if w != nil && r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	}

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var syntaxError *json.SyntaxError
		var unmarshalTypeError *json.UnmarshalTypeError
		var invalidUnmarshalError *json.InvalidUnmarshalError
		var maxBytesError *http.MaxBytesError

		switch {
		case errors.As(err, &syntaxError):
			return fmt.Errorf("body contains badly-formed JSON (at character %d)", syntaxError.Offset)
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("body contains badly-formed JSON")
		case errors.As(err, &unmarshalTypeError):
			if unmarshalTypeError.Field != "" {
				return fmt.Errorf("body contains incorrect JSON type for field %q", unmarshalTypeError.Field)
			}
			return fmt.Errorf("body contains incorrect JSON type (at character %d)", unmarshalTypeError.Offset)
		case errors.Is(err, io.EOF):
			return errors.New("body must not be empty")
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			fieldName := strings.TrimPrefix(err.Error(), "json: unknown field ")
			return fmt.Errorf("body contains unknown key %s", fieldName)
		case errors.As(err, &maxBytesError):
			return fmt.Errorf("body must not be larger than %d bytes", maxBytesError.Limit)
		case errors.As(err, &invalidUnmarshalError):
			panic(err)
		default:
			return err
		}
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("body must only contain a single JSON value")
	}

	TrimStrings(dst)
	return nil
}

// TrimStrings recursively trims leading and trailing whitespace on all exported
// string fields inside structs, pointers, and slices.
func TrimStrings(v any) {
	if v == nil {
		return
	}
	rv := reflect.ValueOf(v)
	trimReflectValue(rv)
}

func trimReflectValue(rv reflect.Value) {
	switch rv.Kind() {
	case reflect.Ptr:
		if !rv.IsNil() {
			trimReflectValue(rv.Elem())
		}
	case reflect.Struct:
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			if !f.CanSet() {
				continue
			}
			switch f.Kind() {
			case reflect.String:
				f.SetString(strings.TrimSpace(f.String()))
			case reflect.Ptr, reflect.Struct, reflect.Slice:
				trimReflectValue(f)
			}
		}
	case reflect.Slice:
		for i := 0; i < rv.Len(); i++ {
			elem := rv.Index(i)
			if elem.Kind() == reflect.String && elem.CanSet() {
				elem.SetString(strings.TrimSpace(elem.String()))
			} else {
				trimReflectValue(elem)
			}
		}
	}
}
