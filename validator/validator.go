// Package validator provides lightweight, zero-dependency input validation helpers.
package validator

import (
	"regexp"
	"slices"
)

var (
	EmailRX     = regexp.MustCompile("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
	HasLetterRX = regexp.MustCompile("[a-zA-Z]")
	HasNumberRX = regexp.MustCompile("[0-9]")
	DigitsRX    = regexp.MustCompile("^[0-9]+$")
	UUIDRX      = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
	PhoneRX     = regexp.MustCompile(`^\+?[1-9]\d{1,14}$`)
)

// Validator collects field-level validation errors.
type Validator struct {
	Errors map[string]string
}

// New creates a Validator with an initialized error map.
func New() *Validator {
	return &Validator{Errors: make(map[string]string)}
}

// Valid reports whether no validation errors have been recorded.
func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

// AddError records an error message for key if one is not already present.
func (v *Validator) AddError(key, message string) {
	if _, exists := v.Errors[key]; !exists {
		v.Errors[key] = message
	}
}

// Check records an error message for key when ok is false.
func (v *Validator) Check(ok bool, key, message string) {
	if !ok {
		v.AddError(key, message)
	}
}

// In reports whether value is present in list.
func In(value string, list ...string) bool {
	return slices.Contains(list, value)
}

// Matches reports whether value matches rx.
func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}

// Unique reports whether all elements in values are distinct.
func Unique(values []string) bool {
	seen := make(map[string]struct{}, len(values))
	for _, v := range values {
		if _, exists := seen[v]; exists {
			return false
		}
		seen[v] = struct{}{}
	}
	return true
}
