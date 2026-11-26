package storage

import (
	"crypto/sha256"
	"encoding/hex"
)

type AccessToken struct {
	ID, Hash                     string
	UserID, ExpiresTs, CreatedTs int64
	Revoked                      bool
}

func HashAccessToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
