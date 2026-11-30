package dbx

import (
	"fmt"
	"testing"
)

type fakePGError struct {
	code string
}

func (e fakePGError) Error() string    { return "pg error " + e.code }
func (e fakePGError) SQLState() string { return e.code }

func TestSQLStateHelpers(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		check  func(error) bool
		expect bool
	}{
		{
			name:   "unique violation",
			err:    fmt.Errorf("insert user: %w", fakePGError{code: "23505"}),
			check:  IsUniqueViolation,
			expect: true,
		},
		{
			name:   "foreign key violation",
			err:    fakePGError{code: "23503"},
			check:  IsForeignKeyViolation,
			expect: true,
		},
		{
			name:   "deadlock",
			err:    fakePGError{code: "40P01"},
			check:  IsDeadlock,
			expect: true,
		},
		{
			name:   "unrelated error",
			err:    fmt.Errorf("connection refused"),
			check:  IsUniqueViolation,
			expect: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.check(tc.err); got != tc.expect {
				t.Fatalf("got %v, want %v", got, tc.expect)
			}
		})
	}
}
