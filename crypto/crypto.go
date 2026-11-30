// Package crypto provides domain-agnostic cryptographic primitives for OTPs,
// HMAC webhook signatures, and SHA-256 hashing.
package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"math/big"
)

// GenerateOTP returns a cryptographically random numeric code of the requested length.
// Defaults to 6 digits if digits <= 0.
func GenerateOTP(digits int) (string, error) {
	if digits <= 0 {
		digits = 6
	}
	const charset = "0123456789"
	out := make([]byte, digits)
	max := big.NewInt(int64(len(charset)))
	for i := range out {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("crypto: failed to generate random digit: %w", err)
		}
		out[i] = charset[n.Int64()]
	}
	return string(out), nil
}

// SignHMACSHA256 computes a hex-encoded HMAC-SHA256 signature.
func SignHMACSHA256(secret, payload []byte) string {
	return signHMAC(sha256.New, secret, payload)
}

// VerifyHMACSHA256 verifies a hex-encoded HMAC-SHA256 signature in constant time.
func VerifyHMACSHA256(secret, payload []byte, signatureHex string) bool {
	return verifyHMAC(sha256.New, secret, payload, signatureHex)
}

// SignHMACSHA512 computes a hex-encoded HMAC-SHA512 signature.
func SignHMACSHA512(secret, payload []byte) string {
	return signHMAC(sha512.New, secret, payload)
}

// VerifyHMACSHA512 verifies a hex-encoded HMAC-SHA512 signature in constant time.
func VerifyHMACSHA512(secret, payload []byte, signatureHex string) bool {
	return verifyHMAC(sha512.New, secret, payload, signatureHex)
}

func signHMAC(h func() hash.Hash, secret, payload []byte) string {
	mac := hmac.New(h, secret)
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func verifyHMAC(h func() hash.Hash, secret, payload []byte, signatureHex string) bool {
	sigBytes, err := hex.DecodeString(signatureHex)
	if err != nil {
		return false
	}
	mac := hmac.New(h, secret)
	mac.Write(payload)
	return hmac.Equal(sigBytes, mac.Sum(nil))
}

// SHA256Hex returns the lowercase hex-encoded SHA-256 digest of data.
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
