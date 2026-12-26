package main

import (
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"slices"
	"strings"
)

type InlineScripts struct {
}

func (scripts InlineScripts) Hashes(page []byte) []string {
	return scripts.hashesOf(slices.DeleteFunc(scripts.elements(page), scripts.notInline))
}

func (scripts InlineScripts) elements(page []byte) [][]string {
	return scripts.element().FindAllStringSubmatch(strings.ReplaceAll(string(page), "\r\n", "\n"), -1)
}

func (InlineScripts) element() *regexp.Regexp {
	return regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script>`)
}

func (scripts InlineScripts) notInline(element []string) bool {
	return scripts.loaded(element[1]) || scripts.dataOnly(element[1])
}

func (InlineScripts) loaded(attributes string) bool {
	return regexp.MustCompile(`(?i)(^|\s)src\s*=`).MatchString(attributes)
}

func (InlineScripts) dataOnly(attributes string) bool {
	return regexp.MustCompile(`(?i)(^|\s)type\s*=\s*["']?application/(ld\+)?json`).MatchString(attributes)
}

func (scripts InlineScripts) hashesOf(elements [][]string) []string {
	hashes := []string{}
	for _, element := range elements {
		hashes = append(hashes, scripts.hash(element[2]))
	}
	return hashes
}

func (InlineScripts) hash(script string) string {
	sum := sha256.Sum256([]byte(script))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}
