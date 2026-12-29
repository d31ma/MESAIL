package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type UnusedRuleCheck struct {
	Client string
}

func (check UnusedRuleCheck) Problems() ([]Problem, error) {
	files, err := check.files()
	if err != nil {
		return nil, err
	}
	used, err := check.usedNames(files)
	if err != nil {
		return nil, err
	}
	return check.sheetsProblems(files, used)
}

func (check UnusedRuleCheck) files() ([]string, error) {
	files := []string{}
	err := filepath.WalkDir(check.Client, func(name string, entry fs.DirEntry, walkError error) error {
		files = append(files, check.fileName(name, entry)...)
		return check.walkStep(entry, walkError)
	})
	return files, err
}

func (UnusedRuleCheck) fileName(name string, entry fs.DirEntry) []string {
	if entry == nil || entry.IsDir() {
		return nil
	}
	return []string{name}
}

func (check UnusedRuleCheck) walkStep(entry fs.DirEntry, walkError error) error {
	if walkError == nil && entry.IsDir() && entry.Name() == check.vendorFolder() {
		return fs.SkipDir
	}
	return walkError
}

func (UnusedRuleCheck) vendorFolder() string {
	return "vendor"
}

func (check UnusedRuleCheck) usedNames(files []string) (UsedNames, error) {
	used := UsedNames{Words: map[string]bool{}}
	for _, name := range files {
		if err := check.addNames(&used, name); err != nil {
			return used, err
		}
	}
	return used, nil
}

func (check UnusedRuleCheck) addNames(used *UsedNames, name string) error {
	if check.isSheet(name) {
		return nil
	}
	source, err := os.ReadFile(name)
	used.Add(string(source))
	return err
}

func (UnusedRuleCheck) isSheet(name string) bool {
	return filepath.Ext(name) == ".css"
}

func (check UnusedRuleCheck) sheetsProblems(files []string, used UsedNames) ([]Problem, error) {
	problems := []Problem{}
	for _, name := range files {
		found, err := check.fileProblems(name, used)
		if err != nil {
			return nil, err
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

func (check UnusedRuleCheck) fileProblems(name string, used UsedNames) ([]Problem, error) {
	if !check.isSheet(name) {
		return nil, nil
	}
	source, err := os.ReadFile(name)
	return check.sheetProblems(name, string(source), used), err
}

func (check UnusedRuleCheck) sheetProblems(name string, source string, used UsedNames) []Problem {
	problems := []Problem{}
	for _, class := range check.classesOf(source) {
		problems = append(problems, check.classProblems(Problem{File: name}, source, class, used)...)
	}
	return problems
}

func (UnusedRuleCheck) classesOf(source string) []string {
	classes := StyleSheet{Source: source}.Classes()
	slices.Sort(classes)
	return slices.Compact(classes)
}

func (check UnusedRuleCheck) classProblems(place Problem, source string, class string, used UsedNames) []Problem {
	if strings.HasPrefix(class, check.duvayPrefix()) || used.Holds(class) {
		return nil
	}
	place.Line = check.lineOf(source, class)
	place.Reason = "class " + class + " is styled but no view uses it"
	return []Problem{place}
}

func (UnusedRuleCheck) duvayPrefix() string {
	return "w-"
}

func (UnusedRuleCheck) lineOf(source string, class string) int {
	found := regexp.MustCompile(`\.` + regexp.QuoteMeta(class) + `([^\w-]|$)`).FindStringIndex(source)
	return strings.Count(source[:found[0]], "\n") + 1
}
