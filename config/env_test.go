package config

import (
	"testing"
	"time"
)

func TestEnvHelpers(t *testing.T) {
	t.Setenv("WEBKIT_STR", "  hello ")
	if got := EnvString("WEBKIT_STR", "default"); got != "hello" {
		t.Fatalf("EnvString = %q, want hello", got)
	}
	if got := EnvString("WEBKIT_MISSING", "default"); got != "default" {
		t.Fatalf("EnvString missing = %q, want default", got)
	}

	if _, err := EnvRequired("WEBKIT_MISSING"); err == nil {
		t.Fatal("EnvRequired expected error for missing key")
	}
	if got, err := EnvRequired("WEBKIT_STR"); err != nil || got != "hello" {
		t.Fatalf("EnvRequired = (%q, %v), want (hello, nil)", got, err)
	}

	t.Setenv("WEBKIT_INT", "42")
	t.Setenv("WEBKIT_INT_BAD", "abc")
	if got := EnvInt("WEBKIT_INT", 10); got != 42 {
		t.Fatalf("EnvInt = %d, want 42", got)
	}
	if got := EnvInt("WEBKIT_INT_BAD", 10); got != 10 {
		t.Fatalf("EnvInt invalid = %d, want 10", got)
	}

	t.Setenv("WEBKIT_BOOL", "true")
	if !EnvBool("WEBKIT_BOOL", false) {
		t.Fatal("EnvBool expected true")
	}

	t.Setenv("WEBKIT_DUR", "15s")
	if got := EnvDuration("WEBKIT_DUR", time.Second); got != 15*time.Second {
		t.Fatalf("EnvDuration = %v, want 15s", got)
	}
}
