package application

import (
	"slices"

	"mesail.dev/tools/cli/command"
)

type Line struct {
	Words   []string
	Literal []string
	JSON    bool
}

func (line Line) Read(values []string) Line {
	before, after := line.split(values)
	return Line{Words: line.words(before), Literal: after, JSON: line.asksForJSON(before)}
}

func (line Line) words(values []string) []string {
	return slices.DeleteFunc(slices.Clone(values), line.isJSONFlag)
}

func (line Line) asksForJSON(values []string) bool {
	return slices.ContainsFunc(values, line.isJSONFlag)
}

func (Line) split(values []string) ([]string, []string) {
	end := slices.Index(values, "--")
	if end < 0 {
		return values, nil
	}
	return values[:end], values[end+1:]
}

func (Line) isJSONFlag(value string) bool {
	return value == "--"+command.GlobalFlags{}.JSON().Name
}
