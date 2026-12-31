package command

import (
	"strings"
	"unicode"
)

type Plain struct{}

func (plain Plain) Text(value string) string {
	return strings.Map(plain.kept, value)
}

func (plain Plain) Lines(value string) []string {
	return plain.cleaned(strings.Split(strings.ReplaceAll(value, "\t", " "), "\n"))
}

func (plain Plain) cleaned(lines []string) []string {
	for position, line := range lines {
		lines[position] = plain.Text(line)
	}
	return lines
}

func (Plain) kept(letter rune) rune {
	if unicode.IsControl(letter) || unicode.Is(unicode.Cf, letter) {
		return -1
	}
	return letter
}
