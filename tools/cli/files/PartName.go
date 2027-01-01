package files

import (
	"crypto/rand"
	"strings"
)

type PartName struct{}

func (name PartName) New() string {
	return name.prefix() + rand.Text()
}

func (name PartName) Matches(text string) bool {
	random, found := strings.CutPrefix(text, name.prefix())
	return found && len(random) == name.length() && strings.Trim(random, name.alphabet()) == ""
}

func (PartName) prefix() string {
	return ".mesail-part-"
}

func (PartName) length() int {
	const characters = 26
	return characters
}

func (PartName) alphabet() string {
	const base32 = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	return base32
}
