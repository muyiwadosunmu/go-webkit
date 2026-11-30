package validator

import "testing"

func TestValidator(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(v *Validator)
		wantValid bool
		wantKey   string
		wantMsg   string
	}{
		{
			name:      "empty validator is valid",
			setup:     func(v *Validator) {},
			wantValid: true,
		},
		{
			name: "passing check stays valid",
			setup: func(v *Validator) {
				v.Check(true, "email", "invalid")
			},
			wantValid: true,
		},
		{
			name: "failing check records first error only",
			setup: func(v *Validator) {
				v.Check(false, "email", "first error")
				v.Check(false, "email", "second error")
			},
			wantValid: false,
			wantKey:   "email",
			wantMsg:   "first error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v := New()
			tc.setup(v)
			if got := v.Valid(); got != tc.wantValid {
				t.Fatalf("Valid() = %v, want %v", got, tc.wantValid)
			}
			if !tc.wantValid && v.Errors[tc.wantKey] != tc.wantMsg {
				t.Fatalf("Errors[%q] = %q, want %q", tc.wantKey, v.Errors[tc.wantKey], tc.wantMsg)
			}
		})
	}
}

func TestHelpers(t *testing.T) {
	if !In("ngn", "usd", "ngn", "gbp") {
		t.Fatal("In() expected true")
	}
	if In("eur", "usd", "ngn") {
		t.Fatal("In() expected false")
	}
	if !Matches("dev@example.com", EmailRX) {
		t.Fatal("EmailRX expected match")
	}
	if Matches("not-an-email", EmailRX) {
		t.Fatal("EmailRX expected no match")
	}
	if !Matches("550e8400-e29b-41d4-a716-446655440000", UUIDRX) {
		t.Fatal("UUIDRX expected match")
	}
	if !Unique([]string{"a", "b", "c"}) {
		t.Fatal("Unique() expected true")
	}
	if Unique([]string{"a", "b", "a"}) {
		t.Fatal("Unique() expected false")
	}
}
