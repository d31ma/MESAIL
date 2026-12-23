package main

import "regexp"

type StyleSheet struct {
	Source string
}

func (sheet StyleSheet) Classes() []string {
	classes := []string{}
	for _, selector := range sheet.selectors() {
		classes = append(classes, sheet.classesIn(selector)...)
	}
	return classes
}

func (sheet StyleSheet) selectors() []string {
	return regexp.MustCompile(`[^{};]+\{`).FindAllString(sheet.code(), -1)
}

func (sheet StyleSheet) code() string {
	ignored := regexp.MustCompile(`(?s)/\*.*?\*/|"[^"\n]*"|'[^'\n]*'`)
	return ignored.ReplaceAllString(sheet.Source, "")
}

func (StyleSheet) classesIn(selector string) []string {
	classes := []string{}
	for _, match := range regexp.MustCompile(`\.(-?[A-Za-z_][\w-]*)`).FindAllStringSubmatch(selector, -1) {
		classes = append(classes, match[1])
	}
	return classes
}
