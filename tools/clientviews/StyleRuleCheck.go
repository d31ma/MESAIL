package main

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type StyleRuleCheck struct {
	Client string
}

func (check StyleRuleCheck) Problems(views []string) ([]Problem, error) {
	shared, err := check.sharedClasses()
	if err != nil {
		return nil, err
	}
	return check.viewsProblems(views, shared)
}

func (check StyleRuleCheck) sharedClasses() (map[string]bool, error) {
	shared := map[string]bool{}
	err := filepath.WalkDir(check.Client, func(name string, entry fs.DirEntry, walkError error) error {
		if walkError != nil {
			return walkError
		}
		return check.addShared(shared, name)
	})
	return shared, err
}

func (check StyleRuleCheck) addShared(shared map[string]bool, name string) error {
	if filepath.Ext(name) != ".css" || filepath.Base(name) == check.ownSheet() {
		return nil
	}
	return check.addClasses(shared, name)
}

func (StyleRuleCheck) ownSheet() string {
	return "view.css"
}

func (check StyleRuleCheck) addClasses(styled map[string]bool, name string) error {
	source, err := os.ReadFile(name)
	check.markClasses(styled, StyleSheet{Source: string(source)}.Classes())
	return err
}

func (StyleRuleCheck) markClasses(styled map[string]bool, classes []string) {
	for _, class := range classes {
		styled[class] = true
	}
}

func (check StyleRuleCheck) viewsProblems(views []string, shared map[string]bool) ([]Problem, error) {
	problems := []Problem{}
	for _, view := range views {
		found, err := check.oneViewProblems(view, shared)
		if err != nil {
			return nil, err
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

func (check StyleRuleCheck) oneViewProblems(view string, shared map[string]bool) ([]Problem, error) {
	source, err := os.ReadFile(view)
	if err != nil {
		return nil, err
	}
	styled := maps.Clone(shared)
	err = check.addOwnClasses(styled, view)
	return check.viewProblems(view, string(source), styled), err
}

func (check StyleRuleCheck) addOwnClasses(styled map[string]bool, view string) error {
	err := check.addClasses(styled, filepath.Join(filepath.Dir(view), check.ownSheet()))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (check StyleRuleCheck) viewProblems(view string, source string, styled map[string]bool) []Problem {
	problems := []Problem{}
	for _, match := range check.classAttribute().FindAllStringSubmatchIndex(source, -1) {
		line := strings.Count(source[:match[2]], "\n") + 1
		problems = append(problems, check.attributeProblems(Problem{File: view, Line: line}, source[match[2]:match[3]], styled)...)
	}
	return problems
}

func (StyleRuleCheck) classAttribute() *regexp.Regexp {
	return regexp.MustCompile(`\sclass\s*=\s*"([^"]*)"`)
}

func (check StyleRuleCheck) attributeProblems(place Problem, value string, styled map[string]bool) []Problem {
	problems := []Problem{}
	for _, class := range strings.Fields(value) {
		problems = append(problems, check.classProblem(place, class, styled)...)
	}
	return problems
}

func (StyleRuleCheck) classProblem(place Problem, class string, styled map[string]bool) []Problem {
	if styled[class] || strings.ContainsAny(class, "{}") {
		return nil
	}
	place.Reason = "class " + class + " has no style rule"
	return []Problem{place}
}
