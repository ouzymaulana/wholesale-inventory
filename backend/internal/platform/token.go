package platform

import (
	"crypto/rand"
	"crypto/sha256"
)

// NewToken returns a random token (128 bits, base32 text) and its SHA-256 hash.
// Give the token to the user (cookie or email link); store only the hash.
func NewToken() (token string, hash []byte) {
	token = rand.Text()
	return token, HashToken(token)
}

// HashToken is how a token is looked up in the database.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
