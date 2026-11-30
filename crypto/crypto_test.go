package crypto

import (
	"testing"
)

func TestGenerateOTP(t *testing.T) {
	tests := []struct {
		name   string
		digits int
		want   int
	}{
		{name: "default 6 digits", digits: 0, want: 6},
		{name: "4 digit pin", digits: 4, want: 4},
		{name: "8 digit code", digits: 8, want: 8},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			otp, err := GenerateOTP(tc.digits)
			if err != nil {
				t.Fatalf("GenerateOTP() error = %v", err)
			}
			if len(otp) != tc.want {
				t.Fatalf("len(otp) = %d, want %d", len(otp), tc.want)
			}
			for _, ch := range otp {
				if ch < '0' || ch > '9' {
					t.Fatalf("non-digit character %q in %q", ch, otp)
				}
			}
		})
	}
}

func TestHMACAndHash(t *testing.T) {
	secret := []byte("super-secret")
	payload := []byte(`{"event":"charge.success"}`)

	sig256 := SignHMACSHA256(secret, payload)
	if !VerifyHMACSHA256(secret, payload, sig256) {
		t.Fatal("VerifyHMACSHA256 failed for valid signature")
	}
	if VerifyHMACSHA256(secret, []byte("tampered"), sig256) {
		t.Fatal("VerifyHMACSHA256 succeeded for tampered payload")
	}

	sig512 := SignHMACSHA512(secret, payload)
	if !VerifyHMACSHA512(secret, payload, sig512) {
		t.Fatal("VerifyHMACSHA512 failed for valid signature")
	}
	if VerifyHMACSHA512(secret, payload, "not-hex") {
		t.Fatal("VerifyHMACSHA512 succeeded for invalid hex")
	}

	if got := SHA256Hex([]byte("abc")); len(got) != 64 {
		t.Fatalf("SHA256Hex length = %d, want 64", len(got))
	}
}
