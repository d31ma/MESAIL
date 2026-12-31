package keystore

import "regexp"

type Secret struct {
	Value string
}

func (secret Secret) Storable() bool {
	const longest = 3900
	const safe = `^[A-Za-z0-9._~+/=-]+$`
	return len(secret.Value) <= longest && regexp.MustCompile(safe).MatchString(secret.Value)
}
