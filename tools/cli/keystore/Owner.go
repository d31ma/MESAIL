package keystore

import (
	"crypto/sha256"
	"encoding/hex"
)

type Owner struct {
	Server string
	Person string
}

func (owner Owner) Account() string {
	sum := sha256.Sum256([]byte(owner.Server + "\x00" + owner.Person))
	return hex.EncodeToString(sum[:])
}
