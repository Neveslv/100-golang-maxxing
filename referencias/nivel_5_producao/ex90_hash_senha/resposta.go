package referencia

import (
	"crypto/sha256"
	"encoding/hex"
)

func HashSenha(senha string) string {
	digest := sha256.Sum256([]byte(senha))
	return hex.EncodeToString(digest[:])
}

func ValidarSenha(senha, hash string) bool {
	return HashSenha(senha) == hash
}
