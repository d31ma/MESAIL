package main

import (
	"regexp"
	"slices"
	"strings"
)

type UsedNames struct {
	Words    map[string]bool
	Prefixes []string
}

func (names *UsedNames) Add(source string) {
	names.addWords(source)
	names.addPrefixes(source)
}

func (names UsedNames) Holds(class string) bool {
	starts := func(prefix string) bool { return strings.HasPrefix(class, prefix) }
	return names.Words[class] || slices.ContainsFunc(names.Prefixes, starts)
}

func (names *UsedNames) addWords(source string) {
	for _, word := range regexp.MustCompile(`[A-Za-z_][\w-]*`).FindAllString(source, -1) {
		names.Words[word] = true
	}
}

func (names *UsedNames) addPrefixes(source string) {
	for _, match := range regexp.MustCompile(`([A-Za-z_][\w-]*-)\{`).FindAllStringSubmatch(source, -1) {
		names.Prefixes = append(names.Prefixes, match[1])
	}
}
