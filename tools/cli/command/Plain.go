package command

import (
	"strings"
	"unicode"
)

type Plain struct{}

func (plain Plain) Text(value string) string {
	return strings.Map(plain.kept, value)
}

func (Plain) kept(letter rune) rune {
	if unicode.IsControl(letter) || unicode.Is(unicode.Cf, letter) {
		return -1
	}
	return letter
}
