package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type ScriptHashList struct {
}

func (ScriptHashList) Name() string {
	return "csp-script-hashes.txt"
}

func (list ScriptHashList) Write(folder string) error {
	hashes, err := list.collect(folder)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, list.Name()), []byte(strings.Join(hashes, "\n")), list.mode())
}

func (ScriptHashList) mode() fs.FileMode {
	return 0o644
}

func (list ScriptHashList) collect(folder string) ([]string, error) {
	found := []string{}
	err := filepath.WalkDir(folder, func(path string, _ fs.DirEntry, walkError error) error {
		return list.add(&found, path, walkError)
	})
	slices.Sort(found)
	return slices.Compact(found), err
}

func (list ScriptHashList) add(found *[]string, path string, walkError error) error {
	if walkError != nil || filepath.Ext(path) != ".html" {
		return walkError
	}
	return list.addPage(found, path)
}

func (ScriptHashList) addPage(found *[]string, path string) error {
	page, err := os.ReadFile(path)
	*found = append(*found, InlineScripts{}.Hashes(page)...)
	return err
}

func (list ScriptHashList) Sources(content []byte) string {
	return list.quoted(slices.DeleteFunc(strings.Fields(string(content)), list.invalid))
}

func (ScriptHashList) invalid(line string) bool {
	return !regexp.MustCompile(`^sha256-[A-Za-z0-9+/]{43}=$`).MatchString(line)
}

func (ScriptHashList) quoted(hashes []string) string {
	sources := strings.Builder{}
	for _, hash := range hashes {
		sources.WriteString(" '" + hash + "'")
	}
	return sources.String()
}
