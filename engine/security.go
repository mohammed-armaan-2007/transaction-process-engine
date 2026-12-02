package engine

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// HashPIN converts a plaintext PIN into a SHA-256 hexadecimal digest.
//
// Security note: This assessment explicitly requires SHA-256 PIN hashing.
// In production banking systems, SHA-256 alone is not sufficient: production
// environments require per-record random salts, slow key-derivation functions
// (such as Argon2id, bcrypt, or PBKDF2), Hardware Security Modules (HSMs)
// using encrypted PIN blocks, strict rate limiting, and account lockout controls.
func HashPIN(pin string) string {
	sum := sha256.Sum256([]byte(pin))
	return hex.EncodeToString(sum[:])
}

// VerifyPIN hashes the input PIN with SHA-256 and compares it in constant time
// against the stored hexadecimal hash.
func VerifyPIN(inputPIN, storedHash string) bool {
	if inputPIN == "" || storedHash == "" {
		return false
	}
	inputHash := HashPIN(inputPIN)
	return subtle.ConstantTimeCompare([]byte(inputHash), []byte(storedHash)) == 1
}
